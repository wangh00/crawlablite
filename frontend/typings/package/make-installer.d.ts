import { ComponentOptionsMixin, Plugin } from 'vue';
declare const makeInstaller: (items?: [string, ComponentOptionsMixin][]) => Plugin;
export default makeInstaller;
