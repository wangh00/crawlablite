import {ComponentOptionsMixin} from 'vue';
import CodeMirror from 'codemirror';
import 'codemirror/mode/meta';

export const mapElements = (elements: any) => {
  return Object.keys(elements).map((name) => [name, elements[name]] as [string, ComponentOptionsMixin]);
};

export const importStylesheets = async () => {
  // Layout components measure their toolbar heights on mount. Load base CSS
  // first, then our overrides, before mounting to avoid caching unstyled sizes.
  await Promise.all([
    import('normalize.css/normalize.css'),
    import('element-plus/theme-chalk/index.css'),
    import('codemirror/lib/codemirror.css'),
  ]);
  await import('@/styles/index.scss');
};

export const importScripts = () => {
  // TODO: implement
};

export const initWindowGlobals = () => {
  window.CodeMirror = CodeMirror;
};
