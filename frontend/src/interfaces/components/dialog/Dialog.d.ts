interface DialogProps {
  visible: boolean;
  modalClass?: string;
  title?: string;
  width?: string;
  zIndex?: number;
  confirmDisabled?: boolean;
  confirmLoading?: boolean;
  busy?: boolean;
  dirty?: boolean;
  className?: string;
}

type DialogKey = 'create' | 'edit' | 'run' | 'uploadFiles';

interface DialogVisible {
  createEdit: boolean;
}
