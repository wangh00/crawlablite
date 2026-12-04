package user

import (
	"crawlablite.local/core/constants"
	"crawlablite.local/core/errors"
	"crawlablite.local/core/interfaces"
	legacyModels "crawlablite.local/core/models/models"
	"crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/utils"
	mongo2 "crawlablite.local/db/mongo"
	"crawlablite.local/trace"
	"github.com/apex/log"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"sync"
	"time"
)

type ServiceV2 struct {
	jwtSecret        string
	jwtSigningMethod jwt.SigningMethod
	modelSvc         *service.ModelServiceV2[models.UserV2]
}

func (svc *ServiceV2) Init() (err error) {
	// Existing accounts, including a renamed administrator, must never trigger
	// creation of a fresh default administrator during an upgrade.
	n, err := svc.modelSvc.Count(bson.M{})
	if err != nil {
		return err
	}
	if n > 0 {
		return svc.migrateLegacyTokens()
	}
	if err = svc.Create(constants.DefaultAdminUsername, constants.DefaultAdminPassword, constants.RoleAdmin, "", primitive.NilObjectID); err != nil {
		return err
	}
	return svc.migrateLegacyTokens()
}

func (svc *ServiceV2) SetJwtSecret(secret string) {
	svc.jwtSecret = secret
}

func (svc *ServiceV2) SetJwtSigningMethod(method jwt.SigningMethod) {
	svc.jwtSigningMethod = method
}

func (svc *ServiceV2) Create(username, password, role, email string, by primitive.ObjectID) (err error) {
	// validate options
	if username == "" || password == "" {
		return trace.TraceError(errors.ErrorUserMissingRequiredFields)
	}
	if len(password) < 5 {
		return trace.TraceError(errors.ErrorUserInvalidPassword)
	}

	// normalize options
	if role == "" {
		role = constants.RoleNormal
	}

	// check if user exists
	if u, err := svc.modelSvc.GetOne(bson.M{"username": username}, nil); err == nil && u != nil && !u.Id.IsZero() {
		return trace.TraceError(errors.ErrorUserAlreadyExists)
	}

	// transaction
	return mongo2.RunTransaction(func(ctx mongo.SessionContext) error {
		// add user
		u := models.UserV2{
			Username: username,
			Role:     role,
			Password: utils.EncryptMd5(password),
			Email:    email,
		}
		u.SetCreated(by)
		u.SetUpdated(by)
		_, err = svc.modelSvc.InsertOne(u)

		return err
	})
}

func (svc *ServiceV2) Login(username, password string) (token string, u *models.UserV2, err error) {
	u, err = svc.modelSvc.GetOne(bson.M{"username": username}, nil)
	if err != nil {
		return "", nil, err
	}
	if u.Password != utils.EncryptMd5(password) {
		return "", nil, errors.ErrorUserMismatch
	}
	token, err = svc.makeToken(u)
	if err != nil {
		return "", nil, err
	}
	return token, u, nil
}

func (svc *ServiceV2) CheckToken(tokenStr string) (u *models.UserV2, err error) {
	u, _, err = svc.CheckAccessToken(tokenStr)
	return
}

func (svc *ServiceV2) ChangePassword(id primitive.ObjectID, password string, by primitive.ObjectID) (err error) {
	u, err := svc.modelSvc.GetById(id)
	if err != nil {
		return err
	}
	u.Password = utils.EncryptMd5(password)
	u.SetUpdated(by)
	if err = svc.modelSvc.ReplaceById(id, *u); err != nil {
		return err
	}
	return RevokeUserAccessTokens(id)
}

func (svc *ServiceV2) MakeToken(user *models.UserV2) (tokenStr string, err error) {
	return svc.makeToken(user)
}

func (svc *ServiceV2) GetCurrentUser(c *gin.Context) (user interfaces.User, err error) {
	// token string
	tokenStr := c.GetHeader("Authorization")

	// user
	u, err := svc.CheckToken(tokenStr)
	if err != nil {
		return nil, err
	}

	return &legacyModels.User{Id: u.Id, Username: u.Username, Role: u.Role, Email: u.Email}, nil
}

func (svc *ServiceV2) makeToken(user *models.UserV2) (tokenStr string, err error) {
	nonce, err := GenerateAccessCredential(primitive.NewObjectID())
	if err != nil {
		return "", err
	}
	token := jwt.NewWithClaims(svc.jwtSigningMethod, jwt.MapClaims{
		"id":       user.Id,
		"username": user.Username,
		"nbf":      time.Now().Unix(),
		"jti":      nonce,
		"purpose":  "session",
	})
	return token.SignedString([]byte(svc.jwtSecret))
}

func (svc *ServiceV2) checkToken(tokenStr string) (user *models.UserV2, err error) {
	token, err := jwt.Parse(tokenStr, svc.getSecretFunc())
	if err != nil {
		return
	}

	claim, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		err = errors.ErrorUserInvalidType
		return
	}

	if !token.Valid {
		err = errors.ErrorUserInvalidToken
		return
	}

	claimID, ok := claim["id"].(string)
	if !ok {
		return nil, errors.ErrorUserInvalidToken
	}
	id, err := primitive.ObjectIDFromHex(claimID)
	if err != nil {
		return user, err
	}
	username, ok := claim["username"].(string)
	if !ok {
		return nil, errors.ErrorUserInvalidToken
	}
	user, err = svc.modelSvc.GetById(id)
	if err != nil {
		err = errors.ErrorUserNotExists
		return
	}

	if username != user.Username {
		err = errors.ErrorUserMismatch
		return
	}

	return
}

func (svc *ServiceV2) getSecretFunc() jwt.Keyfunc {
	return func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.ErrorUserInvalidToken
		}
		return []byte(svc.jwtSecret), nil
	}
}

func newUserServiceV2() (svc *ServiceV2, err error) {
	secret, e := privateJWTSecret()
	if e != nil {
		return nil, e
	}
	// service
	svc = &ServiceV2{
		modelSvc:         service.NewModelServiceV2[models.UserV2](),
		jwtSecret:        secret,
		jwtSigningMethod: jwt.SigningMethodHS256,
	}

	// initialize
	if err := svc.Init(); err != nil {
		log.Errorf("failed to initialize user service: %v", err)
		return nil, trace.TraceError(err)
	}

	return svc, nil
}

var userSvcV2 *ServiceV2
var userSvcV2Once sync.Once

func GetUserServiceV2() (svc *ServiceV2, err error) {
	userSvcV2Once.Do(func() {
		userSvcV2, err = newUserServiceV2()
		if err != nil {
			return
		}
	})
	return userSvcV2, nil
}
