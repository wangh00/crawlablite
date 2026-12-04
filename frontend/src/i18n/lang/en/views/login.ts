const login: LViewsLogin = {
  loginForm: {
    username: 'Username',
    password: 'Password',
    confirmPassword: 'Confirm Password',
    email: 'Email',
    signUp: 'Sign Up',
    signIn: 'Sign In',
  },
  forgotPassword: {
    label: 'Forgot Password',
    content: 'Contact your platform administrator to recover account access. This page does not reset passwords.',
  },
  presentation: {
    heroLine1: "Your crawlers.",
    heroLine2: "One workspace.",
    heroDescription: "Manage crawlers, execution logs and data sources in one place. Keep every collection task easy to follow.",
    spiders: "Crawlers",
    tasks: "Tasks",
    results: "Results",
    capabilities: "Lightweight · Multi-node · Flexible storage",
    formTitle: "Welcome back",
    formDescription: "Sign in to continue managing your collection tasks.",
    accountPlaceholder: "Enter your username",
    passwordPlaceholder: "Enter your password",
    accountNote: "Use your configured platform account",
    signingIn: "Signing in…",
    showPassword: "Show password",
    hidePassword: "Hide password",
    language: "Change language",
    platform: "Lightweight crawler management",
  },
  documentation: 'Documentation',
  mobile: {
    warning: 'You are running on a mobile device, which is not optimized yet. Please try with a laptop or desktop.'
  },
  errors: {
    incorrectUsername: 'Please enter the correct username',
    passwordLength: 'Password length should be no shorter than 5',
    passwordSame: 'Two passwords must be the same',
    unauthorized: 'Unauthorized. Please check username and password.',
    noTokenReturned: 'No token returned',
  },
};

export default login;
