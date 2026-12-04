<template>
  <cl-form
    v-if="form"
    ref="formRef"
    :model="form"
    :rules="formRules"
    :selective="isSelectiveForm"
    :inline="!compact"
    :label-width="compact ? '0px' : '150px'"
    :label-position="compact ? 'top' : 'right'"
    :class="{compact}"
    class="user-form"
  >
    <!-- Row -->
    <cl-form-item
      :span="2"
      :label="t('components.user.form.username')"
      prop="username"
      required
    >
      <el-input
        v-locate="'username'"
        v-model="form.username"
        :disabled="isFormItemDisabled('username')"
        :placeholder="t('components.user.form.username')"
      />
    </cl-form-item>
    <cl-form-item
      :span="2"
      :label="t('components.user.form.password')"
      prop="password"
      required
    >
      <el-input
        v-if="(isSelectiveForm || !isDetail) && !isMySettings"
        v-locate="'password'"
        v-model="form.password"
        :disabled="isFormItemDisabled('password')"
        :placeholder="t('components.user.form.password')"
        type="password"
        show-password
        autocomplete="new-password"
      />
      <cl-label-button
        v-else
        id="password"
        class-name="password"
        :icon="['fa','lock']"
        :label="t('components.user.form.changePassword')"
        type="danger"
        @click="onChangePassword"
      />
    </cl-form-item>
    <!-- ./Row -->

    <!-- Row -->
    <cl-form-item
      :span="2"
      :label="t('components.user.form.email')"
      prop="email"
    >
      <el-input
        v-locate="'email'"
        v-model="form.email"
        :disabled="isFormItemDisabled('email')"
        :placeholder="t('components.user.form.email')"
        type="email"
      />
    </cl-form-item>
    <cl-form-item
      :span="2"
      :label="t('components.user.form.role')"
      prop="role"
      required
    >
      <el-select
        v-locate="'role'"
        v-model="form.role"
        :disabled="isFormItemDisabled('role')"
      >
        <el-option v-locate="ROLE_ADMIN" :value="ROLE_ADMIN" :label="t('components.user.role.admin')"/>
        <el-option v-locate="ROLE_NORMAL" :value="ROLE_NORMAL" :label="t('components.user.role.normal')"/>
      </el-select>
    </cl-form-item>
    <!-- ./Row -->
  </cl-form>
</template>

<script lang="ts">
import {computed, defineComponent} from 'vue';
import {useStore} from 'vuex';
import useUser from '@/components/user/user';
import {ROLE_ADMIN, ROLE_NORMAL} from '@/constants/user';
import useUserDetail from '@/views/user/detail/useUserDetail';
import {useI18n} from 'vue-i18n';

export default defineComponent({
  name: 'UserForm',
  props: {compact: {type: Boolean, default: false}},
  setup() {
    // i18n
    const {t} = useI18n();

    // store
    const ns = 'user';
    const store = useStore();

    const {
      activeId,
    } = useUserDetail();

    const {
      onChangePasswordFunc,
    } = useUser(store);

    const onChangePassword = () => onChangePasswordFunc(activeId.value);

    const isDetail = computed<boolean>(() => !!activeId.value);

    return {
      ...useUser(store),
      ROLE_ADMIN,
      ROLE_NORMAL,
      onChangePassword,
      isDetail,
      t,
    };
  },
});
</script>

<style scoped>
.user-form.compact {display: block; width: 100%;}
.user-form.compact :deep(.form-item) {width: 100%; margin: 0;}
.user-form.compact :deep(.el-form-item) {display: block; margin-bottom: 20px;}
.user-form.compact :deep(.el-form-item__label) {display: block; float: none; width: 100%; padding: 0; margin-bottom: 8px; font-size: 13px; font-weight: 500; line-height: 20px; text-align: left; color: #344054;}
.user-form.compact :deep(.el-form-item__content) {display: block; margin-left: 0 !important; width: 100% !important; line-height: 40px;}
.user-form.compact :deep(.el-input__inner) {height: 40px; line-height: 40px;}
.user-form.compact :deep(.el-input__inner:focus) {border-color: #71717a; box-shadow: 0 0 0 2px #18181b14; outline: none;}
.user-form.compact :deep(.el-input__inner:focus-visible) {outline: 2px solid #a1a1aa; outline-offset: 2px;}
.user-form.compact :deep(.el-select) {width: 100%;}
</style>
