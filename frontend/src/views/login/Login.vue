<template>
  <main class="login-page">
    <header class="page-toolbar">
      <span class="toolbar-brand">Crawlablite <span>Lite</span></span>
      <nav class="language-switch" :aria-label="t('views.login.presentation.language')">
        <button type="button" :class="{active: lang === 'zh'}" :aria-pressed="lang === 'zh'" @click="setLang('zh')">中文</button>
        <button type="button" :class="{active: lang === 'en'}" :aria-pressed="lang === 'en'" @click="setLang('en')">English</button>
      </nav>
    </header>

    <section class="login-shell" :aria-label="t('views.login.presentation.formTitle')">
      <aside class="brand-panel">
        <div class="brand-heading">
          <img :src="logo" alt="Crawlablite" class="brand-logo"/>
          <span class="edition-badge">Lite</span>
        </div>
        <div class="brand-copy">
          <p class="eyebrow">CRAWLER WORKSPACE</p>
          <h2>{{ t('views.login.presentation.heroLine1') }}<br/><span>{{ t('views.login.presentation.heroLine2') }}</span></h2>
          <p class="brand-description">{{ t('views.login.presentation.heroDescription') }}</p>
        </div>
        <div class="workflow" aria-hidden="true">
          <div class="workflow-step">
            <span class="workflow-icon"><svg viewBox="0 0 24 24"><path d="m8 8-4 4 4 4m8-8 4 4-4 4m-3-10-2 20"/></svg></span>
            <span>{{ t('views.login.presentation.spiders') }}</span>
          </div>
          <span class="workflow-link"/>
          <div class="workflow-step">
            <span class="workflow-icon"><svg viewBox="0 0 24 24"><path d="M8 5h12M8 12h12M8 19h12M3 5h.01M3 12h.01M3 19h.01"/></svg></span>
            <span>{{ t('views.login.presentation.tasks') }}</span>
          </div>
          <span class="workflow-link"/>
          <div class="workflow-step">
            <span class="workflow-icon"><svg viewBox="0 0 24 24"><ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v14c0 1.7 3.6 3 8 3s8-1.3 8-3V5M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/></svg></span>
            <span>{{ t('views.login.presentation.results') }}</span>
          </div>
        </div>
        <p class="brand-footer">{{ t('views.login.presentation.capabilities') }}</p>
      </aside>

      <div class="form-panel">
        <div class="form-intro">
          <span class="welcome-icon" aria-hidden="true"><svg viewBox="0 0 24 24"><path d="M13 4h6v16h-6M4 12h11m-4-4 4 4-4 4"/></svg></span>
          <h1>{{ t('views.login.presentation.formTitle') }}</h1>
          <p>{{ t('views.login.presentation.formDescription') }}</p>
        </div>
        <el-form ref="loginFormRef" :model="loginForm" :rules="loginRules" class="login-form" label-position="top" autocomplete="on" @submit.prevent="onLogin">
          <el-form-item prop="username" :label="t('views.login.loginForm.username')" for="login-username">
            <el-input id="login-username" v-model="loginForm.username" :label="t('views.login.loginForm.username')" :placeholder="t('views.login.presentation.accountPlaceholder')" name="username" type="text" autocomplete="username" size="large" :disabled="loading">
              <template #prefix><svg class="field-icon" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="8" r="4"/><path d="M4 21v-2a8 8 0 0 1 16 0v2"/></svg></template>
            </el-input>
          </el-form-item>
          <el-form-item prop="password" :label="t('views.login.loginForm.password')" for="login-password">
            <el-input id="login-password" v-model="loginForm.password" :label="t('views.login.loginForm.password')" :placeholder="t('views.login.presentation.passwordPlaceholder')" name="password" :type="showPassword ? 'text' : 'password'" autocomplete="current-password" size="large" :disabled="loading">
              <template #prefix><svg class="field-icon" viewBox="0 0 24 24" aria-hidden="true"><rect x="4" y="10" width="16" height="12" rx="3"/><path d="M8 10V6a4 4 0 0 1 8 0v4m-4 5v3"/></svg></template>
              <template #suffix>
                <button class="password-toggle" type="button" :disabled="loading" :aria-label="t(showPassword ? 'views.login.presentation.hidePassword' : 'views.login.presentation.showPassword')" :aria-pressed="showPassword" @click="showPassword = !showPassword">
                  <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/><path v-if="showPassword" d="m3 3 18 18"/></svg>
                </button>
              </template>
            </el-input>
          </el-form-item>
          <el-form-item v-if="isSignup" prop="confirmPassword" :label="t('views.login.loginForm.confirmPassword')">
            <el-input v-model="loginForm.confirmPassword" :label="t('views.login.loginForm.confirmPassword')" type="password" autocomplete="new-password" size="large"/>
          </el-form-item>
          <el-form-item v-if="isSignup" prop="email" :label="t('views.login.loginForm.email')">
            <el-input v-model="loginForm.email" :label="t('views.login.loginForm.email')" name="email" size="large"/>
          </el-form-item>
          <div class="form-help">
            <el-tooltip :content="t('views.login.forgotPassword.content')" trigger="click">
              <button type="button" class="help-button">{{ t('views.login.forgotPassword.label') }}</button>
            </el-tooltip>
          </div>
          <button v-if="!isSignup" class="login-submit" :disabled="loading" :aria-busy="loading" type="submit">
            <span v-if="loading" class="login-spinner" aria-hidden="true"/>
            <span>{{ t(loading ? 'views.login.presentation.signingIn' : 'views.login.loginForm.signIn') }}</span>
            <svg v-if="!loading" class="submit-arrow" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 12h16m-6-6 6 6-6 6"/></svg>
          </button>
          <button v-else class="login-submit" type="button">{{ t('views.login.loginForm.signUp') }}</button>
        </el-form>
        <p class="form-note">{{ t('views.login.presentation.accountNote') }}</p>
      </div>
    </section>
    <footer class="page-footer"><span>Crawlablite Lite</span><span v-if="systemInfo.version" class="version">{{ systemInfo.version }}</span><span class="footer-divider"/><span>{{ t('views.login.presentation.platform') }}</span></footer>
  </main>
</template>

<script lang="ts">
import {computed, defineComponent, ref} from 'vue';
import {isValidUsername} from '@/utils/validate';
import {useRoute, useRouter} from 'vue-router';
import logo from '@/assets/svg/logo-main.svg';
import {ElMessage} from 'element-plus';
import useRequest from '@/services/request';
import {useStore} from 'vuex';
import {setGlobalLang} from '@/utils/i18n';
import {useI18n} from 'vue-i18n';
import {LOCAL_STORAGE_KEY_TOKEN} from '@/constants/localStorage';

const {
  post,
} = useRequest();

export default defineComponent({
  name: 'Login',
  setup() {
    // store
    const store = useStore();
    const {
      common: commonState,
    } = store.state as RootStoreState;

    // current route
    const route = useRoute();

    // router
    const router = useRouter();

    // i18n
    const {t} = useI18n();

    // loading
    const loading = ref<boolean>(false);

    // is signup
    const isSignup = computed(() => route.path === '/signup');

    // login form
    const loginForm = ref<LoginForm>({
      username: '',
      password: '',
      confirmPassword: '',
      email: '',
    });

    // login form ref
    const loginFormRef = ref();

    const validateUsername = (rule: any, value: any, callback: any) => {
      if (!isValidUsername(value)) {
        callback(new Error(t('views.login.errors.incorrectUsername')));
      } else {
        callback();
      }
    };

    const validatePass = (rule: any, value: any, callback: any) => {
      if (value.length < 5) {
        callback(new Error(t('views.login.errors.passwordLength')));
      } else {
        callback();
      }
    };

    const validateConfirmPass = (rule: any, value: any, callback: any) => {
      if (!isSignup.value) return callback();
      if (value !== loginForm.value.password) {
        callback(new Error(t('views.login.errors.passwordSame')));
      } else {
        callback();
      }
    };

    const loginRules: LoginRules = {
      username: [{required: true, trigger: 'blur', validator: validateUsername}],
      password: [{required: true, trigger: 'blur', validator: validatePass}],
      confirmPassword: [{required: true, trigger: 'blur', validator: validateConfirmPass}]
    };

    const showPassword = ref<boolean>(false);

    const allowRegister = ref<boolean>(false);

    const internalLang = ref<string>(localStorage.getItem('lang') || 'en');

    const lang = computed<string | null>(() => internalLang.value || localStorage.getItem('lang'));

    const setLang = (lang: Lang) => {
      internalLang.value = lang;
      setGlobalLang(lang);
    };

    // validate and perform login request
    const login = async () => {
      // skip if login form ref is empty
      if (!loginFormRef.value) return;

      // validate login form
      await loginFormRef.value.validate();

      // username and password
      const {username, password} = loginForm.value;

      // set loading
      loading.value = true;

      try {
        // perform login request
        const res = await post<LoginForm, ResponseWithData>('/login', {
          username,
          password,
        });

        // validate data
        if (!res?.data) {
          await ElMessage.error(t('views.login.errors.unauthorized'));
          return;
        }

        // set token to local storage
        localStorage.setItem(LOCAL_STORAGE_KEY_TOKEN, res.data);

        // initialize plugins
        // initPlugins(router, store)
        //   .then(() => console.info('[Crawlablite] plugins initialized'))
        //   .catch(e => console.warn('[Crawlablite] initializing plugins with error', e));

        // redirect to home page
        await router.push('/');

      } catch (e: any) {
        // error
        if (e.toString().includes('401')) {
          // unauthorized
          await ElMessage.error(t('views.login.errors.unauthorized'));
        } else {
          // other error
          await ElMessage.error(e.toString());
        }
        throw e;
      } finally {
        // unset loading
        loading.value = false;
      }
    };

    // on login hook
    let submitting = false;
    const onLogin = async () => {
      // Also guard the asynchronous validation phase before login() sets loading.
      if (submitting) return;
      submitting = true;
      try {
        await login();
        await store.dispatch('user/getMe');
      } catch {
        // Field validation and login() already present the error to the user.
      } finally {
        submitting = false;
      }
    };

    const systemInfo = computed<SystemInfo>(() => commonState.systemInfo || {});


    return {
      loginForm,
      loginFormRef,
      loginRules,
      showPassword,
      allowRegister,
      isSignup,
      loading,
      lang,
      logo,
      setLang,
      onLogin,
      systemInfo,
      t,
    };
  },
});
</script>

<style lang="scss" scoped>
.login-page {
  --login-accent: #18181b;
  min-height: 100vh;
  min-height: 100dvh;
  padding: 28px 48px 24px;
  display: flex;
  flex-direction: column;
  background: #fafbfc;
  color: #182132;
  font-family: var(--cl-ui-font);
}
.page-toolbar { width: 100%; max-width: 1120px; margin: 0 auto 24px; display: flex; align-items: center; justify-content: space-between; gap: 16px; }
.toolbar-brand { font-size: 17px; font-weight: 650; letter-spacing: -.4px; span { font-size: 11px; font-weight: 600; color: #64748b; margin-left: 8px; letter-spacing: .3px; } }
.language-switch { display: flex; padding: 3px; border: 1px solid #e0e5ed; border-radius: 12px; background: #fff; button { min-height: 34px; padding: 0 14px; border: 0; border-radius: 9px; background: transparent; color: #596579; font: inherit; font-size: 12px; cursor: pointer; transition: background .2s, color .2s; } button.active { background: #eef4ff; color: #2165cc; font-weight: 600; } }
.login-shell { width: 100%; max-width: 1060px; margin: auto; display: grid; grid-template-columns: 1.08fr 1fr; overflow: hidden; border-radius: 26px; border: 1px solid #e1e6ee; background: #fff; box-shadow: 0 24px 72px rgba(24, 39, 66, .09), 0 4px 12px rgba(24, 39, 66, .03); animation: login-appear .55s cubic-bezier(.22,1,.36,1) both; }
.brand-panel { position: relative; isolation: isolate; overflow: hidden; display: flex; flex-direction: column; min-height: 536px; padding: 42px 46px 30px; background: #101722; color: #fff; }
.brand-panel::before { content: ''; position: absolute; inset: 0; z-index: -1; background: linear-gradient(rgba(255,255,255,.028) 1px, transparent 1px), linear-gradient(90deg,rgba(255,255,255,.028) 1px,transparent 1px); background-size: 36px 36px; mask-image: linear-gradient(to bottom,transparent,#000 35%); }
.brand-panel::after { content: ''; position: absolute; width: 380px; height: 380px; right: -230px; bottom: -180px; z-index: -1; border: 1px solid rgba(114,167,245,.2); border-radius: 50%; box-shadow: 0 0 0 55px rgba(79,130,220,.025), 0 0 0 110px rgba(79,130,220,.018); }
.brand-heading { display: flex; align-items: center; gap: 12px; }
.brand-logo { display: block; width: 180px; height: 40px; filter: brightness(0) invert(1); }
.edition-badge { font-size: 10px; font-weight: 600; padding: 5px 8px; border-radius: 6px; border: 1px solid #475365; color: #d4e0ef; letter-spacing: .6px; }
.brand-copy { margin-top: 66px; }
.eyebrow { margin: 0 0 17px; font-size: 10px; font-weight: 600; letter-spacing: 2.1px; color: #94aecf; }
.brand-copy h2 { margin: 0; font-size: 36px; font-weight: 650; line-height: 1.42; letter-spacing: -.8px; span { color: #85b8ff; } }
.brand-description { max-width: 365px; margin: 20px 0 0; color: #acb8c9; font-size: 13px; line-height: 1.85; }
.workflow { display: flex; align-items: center; margin-top: 35px; }
.workflow-step { display: flex; align-items: center; gap: 9px; font-size: 11px; color: #d1dceb; }
.workflow-icon { width: 32px; height: 32px; display: grid; place-items: center; border: 1px solid #354255; border-radius: 9px; background: #1d2939; svg { width: 16px; height: 16px; color: #9ac4fc; } }
.workflow-link { width: 25px; height: 1px; margin: 0 12px; background: #45576d; }
.brand-footer { margin: auto 0 0; padding-top: 50px; color: #8e9eb3; font-size: 11px; letter-spacing: .2px; }
.form-panel { padding: 46px 48px 34px; display: flex; flex-direction: column; justify-content: center; }
.welcome-icon { display: grid; place-items: center; width: 40px; height: 40px; margin-bottom: 18px; border-radius: 12px; color: var(--login-accent); background: #edf4ff; svg { width: 21px; height: 21px; } }
.form-intro h1 { margin: 0 0 9px; font-size: 28px; font-weight: 650; letter-spacing: -.6px; line-height: 1.35; }
.form-intro p { margin: 0 0 30px; color: #6b7789; font-size: 13px; line-height: 1.65; }
.login-form { width: 100%; }
.login-form :deep(.el-form-item) { margin-bottom: 24px; }
.login-form :deep(.el-form-item__label) { display: block; width: 100%; padding: 0 0 9px; color: #38465b; font-size: 12px; font-weight: 600; line-height: 18px; }
.login-form :deep(.el-form-item__label::before) { display: none; }
.login-form :deep(.el-input__inner) { height: 50px; padding-left: 42px; padding-right: 48px; border-radius: 12px; border: 1px solid #d9e1ec; background: #fbfcfe; font-size: 14px; color: #263449; transition: border-color .2s, box-shadow .2s, background .2s; }
.login-form :deep(.el-form-item.is-error .el-input__inner) { border-color: #dc4e52; }
.login-form :deep(.el-form-item.is-error .el-input__inner:focus) { box-shadow: 0 0 0 3px rgba(220,78,82,.1); }
.login-form :deep(.el-input__inner::placeholder) { color: #97a3b4; }
.login-form :deep(.el-input__inner:hover) { border-color: #a8bedc; }
.login-form :deep(.el-input__inner:focus) { border-color: var(--login-accent); box-shadow: 0 0 0 3px rgba(40,120,237,.1); background: #fff; outline: none; }
.login-form :deep(.el-input__prefix) { left: 15px; display: flex; align-items: center; color: #8492a7; }
.login-form :deep(.el-input__suffix) { right: 6px; display: flex; align-items: center; }
.login-form :deep(.el-input__suffix-inner) { display: flex; align-items: center; }
.login-form :deep(.el-form-item__error) { padding-top: 5px; font-size: 11px; line-height: 16px; }
.field-icon { width: 17px; height: 17px; }
.password-toggle { width: 38px; height: 38px; display: grid; place-items: center; padding: 0; border: 0; border-radius: 8px; background: transparent; color: #8492a7; cursor: pointer; pointer-events: auto; svg { width: 18px; height: 18px; } &:hover { background: #edf3fb; color: #326ebf; } }
.form-help { display: flex; justify-content: flex-end; margin-top: -8px; margin-bottom: 21px; }
.help-button { min-height: 28px; padding: 0 1px; border: 0; color: #687b96; background: transparent; font: inherit; font-size: 11px; cursor: pointer; &:hover { color: var(--login-accent); } }
.login-submit { display: flex; align-items: center; justify-content: center; gap: 10px; padding: 0 16px; cursor: pointer; font-family: inherit; width: 100%; height: 50px; margin: 0; border-radius: 12px; border: 1px solid var(--login-accent); background: var(--login-accent); color: #fff; font-size: 14px; font-weight: 600; box-shadow: 0 6px 16px rgba(40,120,237,.15); transition: transform .2s, background .2s, box-shadow .2s; &:hover:not(:disabled) { background: #1d68da; border-color: #1d68da; box-shadow: 0 8px 20px rgba(40,120,237,.22); transform: translateY(-1px); } &:active:not(:disabled) { transform: translateY(0); } }
.login-submit:disabled { cursor: wait; opacity: .75; }
.login-spinner { width: 15px; height: 15px; border: 2px solid rgba(255,255,255,.4); border-top-color: #fff; border-radius: 50%; animation: login-spin .8s linear infinite; }
@keyframes login-spin { to { transform: rotate(360deg); } }
.submit-arrow { width: 17px; height: 17px; }
.form-note { margin: 20px 0 0; color: #8590a1; text-align: center; font-size: 11px; line-height: 1.6; }
.page-footer { margin: 25px auto 0; display: flex; align-items: center; justify-content: center; gap: 9px; flex-wrap: wrap; font-size: 10px; color: #8a96a8; .version { color: #65768e; } }
.footer-divider { width: 1px; height: 10px; background: #cbd3df; margin: 0 3px; }
.login-page svg { fill: none; stroke: currentColor; stroke-width: 1.6; stroke-linecap: round; stroke-linejoin: round; }
.login-page button:focus-visible { outline: 2px solid var(--login-accent); outline-offset: 3px; }
@keyframes login-appear { from { opacity: 0; transform: translateY(12px); } to { opacity: 1; transform: translateY(0); } }
@media (min-width: 1440px) { .login-shell { max-width: 1120px; } .brand-panel { min-height: 576px; padding: 48px 52px 36px; } .form-panel { padding: 52px 58px 42px; } }
@media (max-width: 900px) { .login-page { padding: 24px; } .brand-panel { padding: 34px 30px 26px; } .form-panel { padding: 38px 30px 30px; } .brand-copy h2 { font-size: 30px; } .brand-logo { width: 156px; } .workflow-link { width: 14px; margin: 0 8px; } .workflow-step { gap: 6px; } }
@media (max-width: 680px) { .login-page { padding: 18px 18px 22px; } .page-toolbar { margin-bottom: 22px; } .login-shell { display: block; max-width: 440px; border-radius: 20px; } .brand-panel { min-height: auto; padding: 25px 28px; } .brand-copy { margin-top: 15px; } .eyebrow, .brand-description, .workflow, .brand-footer { display: none; } .brand-copy h2 { font-size: 20px; line-height: 1.4; br { display: none; } span { margin-left: 6px; } } .brand-logo { width: 148px; height: 32px; } .form-panel { padding: 30px 28px; } .welcome-icon { display: none; } .form-intro h1 { font-size: 25px; } .form-intro p { margin-bottom: 24px; font-size: 12px; } .login-form :deep(.el-input__inner) { font-size: 16px; } .page-footer { margin-top: 22px; font-size: 9px; } }
@media (min-width: 681px) and (max-height: 780px) { .brand-panel { min-height: 500px; padding: 32px 40px 26px; } .brand-copy { margin-top: 48px; } .brand-footer { padding-top: 32px; } .form-panel { padding: 32px 40px 26px; } .welcome-icon { margin-bottom: 12px; } .form-intro p { margin-bottom: 24px; } .login-form :deep(.el-form-item) { margin-bottom: 22px; } .form-note { margin-top: 16px; } }
@media (prefers-reduced-motion: reduce) { .login-shell, .login-spinner { animation: none; } .login-page *, .login-page *::before, .login-page *::after { transition: none !important; } .login-submit:hover:not(:disabled) { transform: none; } }
.login-shell {border-radius:12px;border-color:#e5e9ef;box-shadow:0 8px 30px #17212f06;}
.brand-panel {background:#f3f7f5;border-color:#e4ebe7;}
.brand-panel::before,.brand-panel::after {display:none;}
.brand-panel .brand-logo {filter:brightness(0) opacity(.82);}
.brand-copy h2 {color:#263442;}
.brand-copy h2 span {color:#2f6b50;}
.brand-description {color:#6f7e8e;}
.brand-panel .eyebrow,.brand-footer {color:#7f8e9e;}
.edition-badge {color:#728674;border-color:#d7e3db;}
.workflow-step {color:#667b6e;}
.workflow-icon {color:#64826e;background:#e8f0eb;}
.workflow-link {background:#cbdcd1;}
.language-switch {border-color:#e5e9ef;border-radius:7px;}
.language-switch button {border-radius:5px;}
.language-switch button.active {background:#f4f4f5;color:#18181b;}
.welcome-icon {background:#edf5f0;color:#527b63;border-radius:9px;}
.login-form :deep(.el-input__inner) {border-color:#dfe6ec;border-radius:7px;}
.login-form :deep(.el-input__inner:focus) {border-color:#a1a1aa;box-shadow:0 0 0 2px #f4f4f5;}
.login-submit {border-radius:7px;box-shadow:none;}
.login-submit:hover:not(:disabled) {background:#27272a;border-color:#27272a;box-shadow:none;transform:none;}
.password-toggle:hover {color:#18181b;background:#f4f4f5;}
.language-switch button, .password-toggle, .help-button {color:#52525b;}
.language-switch button.active {color:#18181b;}
</style>
