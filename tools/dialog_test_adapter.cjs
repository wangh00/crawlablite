// Legacy component fixtures have no mounted window. The actual guard and dirty
// state are exercised separately by test_dialog_ui.cjs.
const {ref} = require('../frontend/node_modules/vue');
module.exports = {
  useDialogDirty: () => ref(false),
  useDialogDismiss: (open, busy) => async close => {
    if (open() && !busy()) close();
  },
};
