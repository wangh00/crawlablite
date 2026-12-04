package mongo

import (
	"context"
	"crawlablite.local/trace"
	"encoding/json"
	"fmt"
	"github.com/apex/log"
	"github.com/cenkalti/backoff/v4"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"sync"
)

var AppName = "crawlablite-db"

var _clientMap = map[string]*mongo.Client{}
var _mu sync.Mutex

func GetMongoClient(opts ...ClientOption) (c *mongo.Client, err error) {
	// client options
	_opts := &ClientOptions{}
	for _, op := range opts {
		op(_opts)
	}
	if _opts.Uri == "" {
		_opts.Uri = viper.GetString("mongo.uri")
	}
	if _opts.Host == "" {
		_opts.Host = viper.GetString("mongo.host")
		if _opts.Host == "" {
			_opts.Host = "localhost"
		}
	}
	if _opts.Port == 0 {
		_opts.Port = viper.GetInt("mongo.port")
		if _opts.Port == 0 {
			_opts.Port = 27017
		}
	}
	if _opts.Db == "" {
		_opts.Db = viper.GetString("mongo.db")
		if _opts.Db == "" {
			_opts.Db = "admin"
		}
	}
	if len(_opts.Hosts) == 0 {
		_opts.Hosts = viper.GetStringSlice("mongo.hosts")
	}
	if _opts.Username == "" {
		_opts.Username = viper.GetString("mongo.username")
	}
	if _opts.Password == "" {
		_opts.Password = viper.GetString("mongo.password")
	}
	if _opts.AuthSource == "" {
		_opts.AuthSource = viper.GetString("mongo.authSource")
		if _opts.AuthSource == "" {
			_opts.AuthSource = "admin"
		}
	}
	if _opts.AuthMechanism == "" {
		_opts.AuthMechanism = viper.GetString("mongo.authMechanism")
	}
	if _opts.AuthMechanismProperties == nil {
		_opts.AuthMechanismProperties = viper.GetStringMapString("mongo.authMechanismProperties")
	}

	// client options key json string
	_optsKeyBytes, err := json.Marshal(_opts)
	if err != nil {
		return nil, trace.TraceError(err)
	}
	_optsKey := string(_optsKeyBytes)

	// attempt to get client by client options
	_mu.Lock()
	c, ok := _clientMap[_optsKey]
	_mu.Unlock()
	if ok {
		return c, nil
	}

	// create new mongo client
	c, err = newMongoClient(_opts.Context, _opts)
	if err != nil {
		return nil, err
	}

	// Avoid leaking a duplicate client created concurrently.
	_mu.Lock()
	if existing := _clientMap[_optsKey]; existing != nil {
		_mu.Unlock()
		_ = c.Disconnect(context.Background())
		return existing, nil
	}
	_clientMap[_optsKey] = c
	_mu.Unlock()

	return c, nil
}

func newMongoClient(ctx context.Context, _opts *ClientOptions) (c *mongo.Client, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	// mongo client options
	mongoOpts := &options.ClientOptions{
		AppName: &AppName,
	}

	if _opts.Uri != "" {
		// uri is set
		mongoOpts.ApplyURI(_opts.Uri)
	} else {
		// uri is unset

		// username and password are set
		if _opts.Username != "" && _opts.Password != "" {
			mongoOpts.SetAuth(options.Credential{
				AuthMechanism:           _opts.AuthMechanism,
				AuthMechanismProperties: _opts.AuthMechanismProperties,
				AuthSource:              _opts.AuthSource,
				Username:                _opts.Username,
				Password:                _opts.Password,
				PasswordSet:             true,
			})
		}

		if len(_opts.Hosts) > 0 {
			// hosts are set
			mongoOpts.SetHosts(_opts.Hosts)
		} else {
			// hosts are unset
			mongoOpts.ApplyURI(fmt.Sprintf("mongodb://%s:%d/%s", _opts.Host, _opts.Port, _opts.Db))
		}
	}

	// attempt to connect with retry
	bp := backoff.NewExponentialBackOff()
	err = backoff.Retry(func() error {
		errMsg := fmt.Sprintf("waiting for connect mongo database, after %f seconds try again.", bp.NextBackOff().Seconds())
		c, err = mongo.NewClient(mongoOpts)
		if err != nil {
			log.WithError(err).Warnf(errMsg)
			return err
		}
		if err := c.Connect(ctx); err != nil {
			log.WithError(err).Warnf(errMsg)
			return err
		}
		return nil
	}, bp)

	return c, nil
}
