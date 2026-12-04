const login: LViewsLogin = {
  loginForm: {
    username: '用户名',
    password: '密码',
    confirmPassword: '确认密码',
    email: '邮箱',
    signUp: '注册',
    signIn: '登录',
  },
  forgotPassword: {
    label: '忘记密码？',
    content: '请联系平台管理员协助恢复账号访问。本页面不会自动重置密码。'
  },
  presentation: {
    heroLine1: "采集任务，",
    heroLine2: "集中管理。",
    heroDescription: "统一管理爬虫、执行日志与数据源，让每一次采集都清晰可追踪。",
    spiders: "爬虫",
    tasks: "任务",
    results: "结果",
    capabilities: "轻量部署 · 多节点执行 · 灵活存储",
    formTitle: "欢迎回来",
    formDescription: "登录你的平台，继续管理采集工作。",
    accountPlaceholder: "请输入用户名",
    passwordPlaceholder: "请输入密码",
    accountNote: "使用已配置的平台账号登录",
    signingIn: "正在登录…",
    showPassword: "显示密码",
    hidePassword: "隐藏密码",
    language: "切换语言",
    platform: "轻量爬虫管理平台",
  },
  documentation: '文档',
  mobile: {
    warning: '您在未优化过的移动端上运行，请使用台式机或笔记本'
  },
  errors: {
    incorrectUsername: '请输入正确的用户名',
    passwordLength: '密码长度不能低于 5',
    passwordSame: '两次密码必须相同',
    unauthorized: '验证失败，请检查用户名和密码',
    noTokenReturned: '未返回令牌',
  }
};

export default login;
