interface DebounceOptions {
    delay?: number;
}
export declare const debounce: <T = any>(fn: Function, options?: DebounceOptions) => Function;
export {};
