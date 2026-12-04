interface LComponentsDialog {
  create: string;
  edit: string;
  dialog: string;
  close: string;
  discard: {title: string; message: string; confirm: string; keepEditing: string};
  type: {
    single: string;
    batch: string;
  };
  batch: {
    add: string;
    editAll: string;
  };
}
