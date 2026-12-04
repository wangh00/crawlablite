import {computed, nextTick, onBeforeUnmount, shallowRef, watch} from 'vue';
import {ElMessageBox} from 'element-plus';
import {useI18n} from 'vue-i18n';

function draftFingerprint(draft: unknown) {
  // Text controls return an empty string after being cleared, even when their
  // initial property was absent. Empty array entries (e.g. argv) still matter.
  return JSON.stringify(draft, function (key, value) {
    return key && value === '' && !Array.isArray(this) ? undefined : value;
  });
}

// Compare the actual draft, including teleported selects and batch fields.
// Capture once when the window opens; never store the draft outside this component.
export function useDialogDirty(open: () => boolean, draft: () => unknown) {
  const baseline = shallowRef<string>();
  // Some editors fill derived defaults when their contents mount.
  watch(open, visible => {
    baseline.value = visible ? draftFingerprint(draft()) : undefined;
  }, {immediate: true, flush: 'post'});
  return computed(() => open() && baseline.value !== draftFingerprint(draft()));
}

export function useDialogDismiss(open: () => boolean, busy: () => boolean, dirty: () => boolean) {
  const {t} = useI18n();
  let confirmingOpening: number | undefined;
  let opening = 0;
  watch(open, () => opening++, {flush: 'sync'});
  onBeforeUnmount(() => opening++);

  return async (dismiss: () => void) => {
    if (!open() || busy() || confirmingOpening === opening) return;
    if (!dirty()) {
      dismiss();
      return;
    }
    const current = opening;
    confirmingOpening = current;
    try {
      // The legacy confirm helper autofocuses "Discard"; place focus on the safe action instead.
      const result = ElMessageBox({
        message: t('components.dialog.discard.message'),
        title: t('components.dialog.discard.title'),
        type: 'warning',
        customClass: 'cl-draft-discard',
        cancelButtonClass: 'cl-keep-editing',
        showCancelButton: true,
        confirmButtonText: t('components.dialog.discard.confirm'),
        cancelButtonText: t('components.dialog.discard.keepEditing'),
        closeOnClickModal: false,
      });
      // Attach the rejection handler before yielding to Vue.
      const confirmed = result.then(action => action === 'confirm', () => false);
      await nextTick();
      const keep = document.querySelectorAll<HTMLButtonElement>('.cl-draft-discard .cl-keep-editing');
      keep[keep.length - 1]?.focus({preventScroll: true});
      if (!await confirmed) return;
    } catch {
      return;
    } finally {
      if (confirmingOpening === current) confirmingOpening = undefined;
    }
    if (current === opening && open() && !busy()) dismiss();
  };
}
