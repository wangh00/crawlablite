<template>
  <el-dialog
    v-bind="$attrs"
    :model-value="modelValue"
    append-to-body
    :width="width"
    :custom-class="['cl-window-dialog', customClass].filter(Boolean).join(' ')"
    :modal-class="['cl-window-overlay', modalClass].filter(Boolean).join(' ')"
    :close-on-click-modal="closeOnClickModal && !busy"
    :close-on-press-escape="closeOnPressEscape"
    :show-close="showClose && !busy"
    :before-close="handleClose"
    @opened="focusWindow"
    @closed="detachKeyboard"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <template v-if="$slots.title" #title><slot name="title"/></template>
    <span ref="marker" hidden aria-hidden="true"/>
    <slot/>
    <template v-if="$slots.footer" #footer><slot name="footer" :dismiss="dismiss"/></template>
  </el-dialog>
</template>

<script lang="ts">
export default {inheritAttrs: false};
</script>

<script setup lang="ts">
import {onBeforeUnmount, ref} from 'vue';
import {useDialogDismiss} from './useDialogDismiss';

const props = withDefaults(defineProps<{
  modelValue: boolean;
  width?: string;
  customClass?: string;
  modalClass?: string;
  busy?: boolean;
  dirty?: boolean;
  closeOnClickModal?: boolean;
  closeOnPressEscape?: boolean;
  showClose?: boolean;
  beforeClose?: (done: () => void) => void;
}>(), {
  width: '640px',
  closeOnClickModal: true,
  closeOnPressEscape: true,
  showClose: true,
});
const emit = defineEmits<{(event: 'update:modelValue', value: boolean): void}>();
const dismiss = useDialogDismiss(() => props.modelValue, () => !!props.busy, () => !!props.dirty);
const marker = ref<HTMLElement>();
let panel: HTMLElement | undefined;

function focusWindow() {
  detachKeyboard();
  panel = marker.value?.closest<HTMLElement>('[role="dialog"]') || undefined;
  if (!panel || !props.modelValue) return;
  panel.addEventListener('keydown', keepTabInWindow);
  if (!panel.contains(document.activeElement)) {
    // Focus the window, not an input that would open the on-screen keyboard.
    panel.tabIndex = -1;
    panel.focus({preventScroll: true});
  }
}

function detachKeyboard() {
  panel?.removeEventListener('keydown', keepTabInWindow);
  panel = undefined;
}
onBeforeUnmount(detachKeyboard);

function keepTabInWindow(event: KeyboardEvent) {
  if (event.key !== 'Tab' || event.defaultPrevented || !panel) return;
  // The installed Element Plus also listens for Tab on document, even from hidden dialogs.
  event.stopPropagation();
  const items = Array.from(panel.querySelectorAll<HTMLElement>(
    'a[href], button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), summary, [tabindex], [contenteditable="true"]',
  )).filter(el => el.tabIndex >= 0 && el.getClientRects().length && !el.closest('[inert], [aria-hidden="true"]'));
  const active = document.activeElement;
  const target = event.shiftKey
    ? (active === items[0] || active === panel ? items[items.length - 1] : undefined)
    : (active === items[items.length - 1] || active === panel ? items[0] : undefined);
  if (target || !items.length) {
    event.preventDefault();
    target?.focus();
  }
}

function handleClose(done: () => void) {
  void dismiss(() => {
    if (props.beforeClose) props.beforeClose(done);
    else done();
  });
}
</script>

<style lang="scss">
.el-overlay.cl-window-overlay > .el-overlay-dialog {
  --cl-window-gutter: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: var(--cl-window-gutter);
  overflow: hidden;
}
.el-message-box.cl-draft-discard { max-width: calc(100vw - 28px); }

// Teleport avoids the sidebar's stacking context and the route's scroll clip.
.cl-window-overlay .el-dialog.cl-window-dialog:not(.is-fullscreen) {
  display: flex;
  flex-direction: column;
  max-width: 100%;
  max-height: calc(100vh - 2 * var(--cl-window-gutter));
  max-height: calc(100dvh - 2 * var(--cl-window-gutter));
  margin: 0;
  overflow: hidden;
  border: 1px solid var(--ui-border, #e5e9ef);
  border-radius: 12px;
  background: var(--ui-panel, #fff);
  color: var(--ui-text, #17212f);

  .el-dialog__header {
    flex: 0 0 auto;
    margin: 0;
    padding: 17px 54px 14px 22px;
    border-bottom: 1px solid var(--ui-border, #e5e9ef);
  }
  .el-dialog__title {
    color: var(--ui-text, #17212f);
    font-size: 18px;
    font-weight: 650;
    line-height: 1.45;
    overflow-wrap: anywhere;
  }
  .el-dialog__body {
    min-height: 0;
    min-width: 0;
    overflow: auto;
    overscroll-behavior: contain;
    padding: 16px 22px;
  }
  .el-dialog__footer {
    flex: 0 0 auto;
    padding: 12px 22px;
    border-top: 1px solid var(--ui-border, #e5e9ef);
    background: var(--ui-panel, #fff);
  }
}

@media (max-width: 620px), (max-height: 520px) {
  .el-overlay.cl-window-overlay > .el-overlay-dialog { --cl-window-gutter: 12px; }
  .cl-window-overlay .el-dialog.cl-window-dialog:not(.is-fullscreen) {
    .el-dialog__header { padding: 13px 48px 12px 15px; }
    .el-dialog__body { padding: 13px 15px; }
    .el-dialog__footer { padding: 10px 15px; }
  }
}
</style>
