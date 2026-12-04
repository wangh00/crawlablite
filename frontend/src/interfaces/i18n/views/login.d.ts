interface LViewsLogin {
  loginForm: {
    username: string;
    password: string;
    confirmPassword: string;
    email: string;
    signUp: string;
    signIn: string;
  };
  forgotPassword: {
    label: string;
    content: string;
  };
  presentation: {
    heroLine1: string;
    heroLine2: string;
    heroDescription: string;
    spiders: string;
    tasks: string;
    results: string;
    capabilities: string;
    formTitle: string;
    formDescription: string;
    accountPlaceholder: string;
    passwordPlaceholder: string;
    accountNote: string;
    signingIn: string;
    showPassword: string;
    hidePassword: string;
    language: string;
    platform: string;
  };
  documentation: string;
  mobile: {
    warning: string;
  };
  errors: {
    incorrectUsername: string;
    passwordLength: string;
    passwordSame: string;
    unauthorized: string;
    noTokenReturned: string;
  };
}
