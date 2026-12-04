declare const _default: import("vue").DefineComponent<{}, {
    onClickPlugin: (p: PublicPlugin) => Promise<void>;
    onInstallPlugin: (p: PublicPlugin) => Promise<void>;
    loadingPublicPlugins: import("vue").Ref<boolean>;
    loadingActivePublicPluginInfo: import("vue").Ref<boolean>;
    isInstalling: (p: PublicPlugin) => boolean;
    isInstalled: (p: PublicPlugin) => boolean;
    getPluginStatus: (p: PublicPlugin) => string;
    t: {
        (key: string | number): string;
        (key: string | number, plural: number, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, defaultMsg: string, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, list: unknown[], options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, list: unknown[], plural: number): string;
        (key: string | number, list: unknown[], defaultMsg: string): string;
        (key: string | number, named: Record<string, unknown>, options?: import("vue-i18n").TranslateOptions): string;
        (key: string | number, named: Record<string, unknown>, plural: number): string;
        (key: string | number, named: Record<string, unknown>, defaultMsg: string): string;
    };
    formRules: {
        readonly [x: string]: {
            readonly trigger?: string;
            readonly type?: import("async-validator").RuleType;
            readonly required?: boolean;
            readonly pattern?: string | RegExp;
            readonly min?: number;
            readonly max?: number;
            readonly len?: number;
            readonly enum?: readonly (string | number | boolean)[];
            readonly whitespace?: boolean;
            readonly fields?: {
                readonly [x: string]: {
                    readonly type?: import("async-validator").RuleType;
                    readonly required?: boolean;
                    readonly pattern?: string | RegExp;
                    readonly min?: number;
                    readonly max?: number;
                    readonly len?: number;
                    readonly enum?: readonly (string | number | boolean)[];
                    readonly whitespace?: boolean;
                    readonly fields?: any;
                    readonly options?: {
                        readonly suppressWarning?: boolean;
                        readonly suppressValidatorError?: boolean;
                        readonly first?: boolean;
                        readonly firstFields?: boolean | readonly string[];
                        readonly messages?: {
                            readonly default?: string | ((...args: unknown[]) => string);
                            readonly required?: string | ((args_0: string) => string);
                            readonly enum?: string | ((args_0: string, args_1: string) => string);
                            readonly whitespace?: string | ((args_0: string) => string);
                            readonly date?: {
                                readonly format?: string | ((...args: unknown[]) => string);
                                readonly parse?: string | ((...args: unknown[]) => string);
                                readonly invalid?: string | ((...args: unknown[]) => string);
                            };
                            readonly types?: {
                                readonly string?: string | ((args_0: string, args_1: string) => string);
                                readonly method?: string | ((args_0: string, args_1: string) => string);
                                readonly array?: string | ((args_0: string, args_1: string) => string);
                                readonly object?: string | ((args_0: string, args_1: string) => string);
                                readonly number?: string | ((args_0: string, args_1: string) => string);
                                readonly date?: string | ((args_0: string, args_1: string) => string);
                                readonly boolean?: string | ((args_0: string, args_1: string) => string);
                                readonly integer?: string | ((args_0: string, args_1: string) => string);
                                readonly float?: string | ((args_0: string, args_1: string) => string);
                                readonly regexp?: string | ((args_0: string, args_1: string) => string);
                                readonly email?: string | ((args_0: string, args_1: string) => string);
                                readonly url?: string | ((args_0: string, args_1: string) => string);
                                readonly hex?: string | ((args_0: string, args_1: string) => string);
                            };
                            readonly string?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly number?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly array?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly pattern?: {
                                readonly mismatch?: string | ((args_0: string, args_1: any, args_2: string | RegExp) => string);
                            };
                        };
                        readonly keys?: readonly string[];
                        readonly error?: (rule: import("async-validator").InternalRuleItem, message: string) => import("async-validator").ValidateError;
                    };
                    readonly defaultField?: any | readonly any[];
                    readonly transform?: (value: any) => any;
                    readonly message?: string | ((a?: string) => string);
                    readonly asyncValidator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | Promise<void>;
                    readonly validator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | import("async-validator").SyncValidateResult;
                } | readonly {
                    readonly type?: import("async-validator").RuleType;
                    readonly required?: boolean;
                    readonly pattern?: string | RegExp;
                    readonly min?: number;
                    readonly max?: number;
                    readonly len?: number;
                    readonly enum?: readonly (string | number | boolean)[];
                    readonly whitespace?: boolean;
                    readonly fields?: any;
                    readonly options?: {
                        readonly suppressWarning?: boolean;
                        readonly suppressValidatorError?: boolean;
                        readonly first?: boolean;
                        readonly firstFields?: boolean | readonly string[];
                        readonly messages?: {
                            readonly default?: string | ((...args: unknown[]) => string);
                            readonly required?: string | ((args_0: string) => string);
                            readonly enum?: string | ((args_0: string, args_1: string) => string);
                            readonly whitespace?: string | ((args_0: string) => string);
                            readonly date?: {
                                readonly format?: string | ((...args: unknown[]) => string);
                                readonly parse?: string | ((...args: unknown[]) => string);
                                readonly invalid?: string | ((...args: unknown[]) => string);
                            };
                            readonly types?: {
                                readonly string?: string | ((args_0: string, args_1: string) => string);
                                readonly method?: string | ((args_0: string, args_1: string) => string);
                                readonly array?: string | ((args_0: string, args_1: string) => string);
                                readonly object?: string | ((args_0: string, args_1: string) => string);
                                readonly number?: string | ((args_0: string, args_1: string) => string);
                                readonly date?: string | ((args_0: string, args_1: string) => string);
                                readonly boolean?: string | ((args_0: string, args_1: string) => string);
                                readonly integer?: string | ((args_0: string, args_1: string) => string);
                                readonly float?: string | ((args_0: string, args_1: string) => string);
                                readonly regexp?: string | ((args_0: string, args_1: string) => string);
                                readonly email?: string | ((args_0: string, args_1: string) => string);
                                readonly url?: string | ((args_0: string, args_1: string) => string);
                                readonly hex?: string | ((args_0: string, args_1: string) => string);
                            };
                            readonly string?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly number?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly array?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly pattern?: {
                                readonly mismatch?: string | ((args_0: string, args_1: any, args_2: string | RegExp) => string);
                            };
                        };
                        readonly keys?: readonly string[];
                        readonly error?: (rule: import("async-validator").InternalRuleItem, message: string) => import("async-validator").ValidateError;
                    };
                    readonly defaultField?: any | readonly any[];
                    readonly transform?: (value: any) => any;
                    readonly message?: string | ((a?: string) => string);
                    readonly asyncValidator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | Promise<void>;
                    readonly validator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | import("async-validator").SyncValidateResult;
                }[];
            };
            readonly options?: {
                readonly suppressWarning?: boolean;
                readonly suppressValidatorError?: boolean;
                readonly first?: boolean;
                readonly firstFields?: boolean | readonly string[];
                readonly messages?: {
                    readonly default?: string | ((...args: unknown[]) => string);
                    readonly required?: string | ((args_0: string) => string);
                    readonly enum?: string | ((args_0: string, args_1: string) => string);
                    readonly whitespace?: string | ((args_0: string) => string);
                    readonly date?: {
                        readonly format?: string | ((...args: unknown[]) => string);
                        readonly parse?: string | ((...args: unknown[]) => string);
                        readonly invalid?: string | ((...args: unknown[]) => string);
                    };
                    readonly types?: {
                        readonly string?: string | ((args_0: string, args_1: string) => string);
                        readonly method?: string | ((args_0: string, args_1: string) => string);
                        readonly array?: string | ((args_0: string, args_1: string) => string);
                        readonly object?: string | ((args_0: string, args_1: string) => string);
                        readonly number?: string | ((args_0: string, args_1: string) => string);
                        readonly date?: string | ((args_0: string, args_1: string) => string);
                        readonly boolean?: string | ((args_0: string, args_1: string) => string);
                        readonly integer?: string | ((args_0: string, args_1: string) => string);
                        readonly float?: string | ((args_0: string, args_1: string) => string);
                        readonly regexp?: string | ((args_0: string, args_1: string) => string);
                        readonly email?: string | ((args_0: string, args_1: string) => string);
                        readonly url?: string | ((args_0: string, args_1: string) => string);
                        readonly hex?: string | ((args_0: string, args_1: string) => string);
                    };
                    readonly string?: {
                        readonly len?: string | ((args_0: string, args_1: number) => string);
                        readonly min?: string | ((args_0: string, args_1: number) => string);
                        readonly max?: string | ((args_0: string, args_1: number) => string);
                        readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                    };
                    readonly number?: {
                        readonly len?: string | ((args_0: string, args_1: number) => string);
                        readonly min?: string | ((args_0: string, args_1: number) => string);
                        readonly max?: string | ((args_0: string, args_1: number) => string);
                        readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                    };
                    readonly array?: {
                        readonly len?: string | ((args_0: string, args_1: number) => string);
                        readonly min?: string | ((args_0: string, args_1: number) => string);
                        readonly max?: string | ((args_0: string, args_1: number) => string);
                        readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                    };
                    readonly pattern?: {
                        readonly mismatch?: string | ((args_0: string, args_1: any, args_2: string | RegExp) => string);
                    };
                };
                readonly keys?: readonly string[];
                readonly error?: (rule: import("async-validator").InternalRuleItem, message: string) => import("async-validator").ValidateError;
            };
            readonly defaultField?: {
                readonly type?: import("async-validator").RuleType;
                readonly required?: boolean;
                readonly pattern?: string | RegExp;
                readonly min?: number;
                readonly max?: number;
                readonly len?: number;
                readonly enum?: readonly (string | number | boolean)[];
                readonly whitespace?: boolean;
                readonly fields?: any;
                readonly options?: {
                    readonly suppressWarning?: boolean;
                    readonly suppressValidatorError?: boolean;
                    readonly first?: boolean;
                    readonly firstFields?: boolean | readonly string[];
                    readonly messages?: {
                        readonly default?: string | ((...args: unknown[]) => string);
                        readonly required?: string | ((args_0: string) => string);
                        readonly enum?: string | ((args_0: string, args_1: string) => string);
                        readonly whitespace?: string | ((args_0: string) => string);
                        readonly date?: {
                            readonly format?: string | ((...args: unknown[]) => string);
                            readonly parse?: string | ((...args: unknown[]) => string);
                            readonly invalid?: string | ((...args: unknown[]) => string);
                        };
                        readonly types?: {
                            readonly string?: string | ((args_0: string, args_1: string) => string);
                            readonly method?: string | ((args_0: string, args_1: string) => string);
                            readonly array?: string | ((args_0: string, args_1: string) => string);
                            readonly object?: string | ((args_0: string, args_1: string) => string);
                            readonly number?: string | ((args_0: string, args_1: string) => string);
                            readonly date?: string | ((args_0: string, args_1: string) => string);
                            readonly boolean?: string | ((args_0: string, args_1: string) => string);
                            readonly integer?: string | ((args_0: string, args_1: string) => string);
                            readonly float?: string | ((args_0: string, args_1: string) => string);
                            readonly regexp?: string | ((args_0: string, args_1: string) => string);
                            readonly email?: string | ((args_0: string, args_1: string) => string);
                            readonly url?: string | ((args_0: string, args_1: string) => string);
                            readonly hex?: string | ((args_0: string, args_1: string) => string);
                        };
                        readonly string?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly number?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly array?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly pattern?: {
                            readonly mismatch?: string | ((args_0: string, args_1: any, args_2: string | RegExp) => string);
                        };
                    };
                    readonly keys?: readonly string[];
                    readonly error?: (rule: import("async-validator").InternalRuleItem, message: string) => import("async-validator").ValidateError;
                };
                readonly defaultField?: any | readonly any[];
                readonly transform?: (value: any) => any;
                readonly message?: string | ((a?: string) => string);
                readonly asyncValidator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | Promise<void>;
                readonly validator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | import("async-validator").SyncValidateResult;
            } | readonly {
                readonly type?: import("async-validator").RuleType;
                readonly required?: boolean;
                readonly pattern?: string | RegExp;
                readonly min?: number;
                readonly max?: number;
                readonly len?: number;
                readonly enum?: readonly (string | number | boolean)[];
                readonly whitespace?: boolean;
                readonly fields?: any;
                readonly options?: {
                    readonly suppressWarning?: boolean;
                    readonly suppressValidatorError?: boolean;
                    readonly first?: boolean;
                    readonly firstFields?: boolean | readonly string[];
                    readonly messages?: {
                        readonly default?: string | ((...args: unknown[]) => string);
                        readonly required?: string | ((args_0: string) => string);
                        readonly enum?: string | ((args_0: string, args_1: string) => string);
                        readonly whitespace?: string | ((args_0: string) => string);
                        readonly date?: {
                            readonly format?: string | ((...args: unknown[]) => string);
                            readonly parse?: string | ((...args: unknown[]) => string);
                            readonly invalid?: string | ((...args: unknown[]) => string);
                        };
                        readonly types?: {
                            readonly string?: string | ((args_0: string, args_1: string) => string);
                            readonly method?: string | ((args_0: string, args_1: string) => string);
                            readonly array?: string | ((args_0: string, args_1: string) => string);
                            readonly object?: string | ((args_0: string, args_1: string) => string);
                            readonly number?: string | ((args_0: string, args_1: string) => string);
                            readonly date?: string | ((args_0: string, args_1: string) => string);
                            readonly boolean?: string | ((args_0: string, args_1: string) => string);
                            readonly integer?: string | ((args_0: string, args_1: string) => string);
                            readonly float?: string | ((args_0: string, args_1: string) => string);
                            readonly regexp?: string | ((args_0: string, args_1: string) => string);
                            readonly email?: string | ((args_0: string, args_1: string) => string);
                            readonly url?: string | ((args_0: string, args_1: string) => string);
                            readonly hex?: string | ((args_0: string, args_1: string) => string);
                        };
                        readonly string?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly number?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly array?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly pattern?: {
                            readonly mismatch?: string | ((args_0: string, args_1: any, args_2: string | RegExp) => string);
                        };
                    };
                    readonly keys?: readonly string[];
                    readonly error?: (rule: import("async-validator").InternalRuleItem, message: string) => import("async-validator").ValidateError;
                };
                readonly defaultField?: any | readonly any[];
                readonly transform?: (value: any) => any;
                readonly message?: string | ((a?: string) => string);
                readonly asyncValidator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | Promise<void>;
                readonly validator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | import("async-validator").SyncValidateResult;
            }[];
            readonly transform?: (value: any) => any;
            readonly message?: string | ((a?: string) => string);
            readonly asyncValidator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | Promise<void>;
            readonly validator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | import("async-validator").SyncValidateResult;
        } | readonly {
            readonly trigger?: string;
            readonly type?: import("async-validator").RuleType;
            readonly required?: boolean;
            readonly pattern?: string | RegExp;
            readonly min?: number;
            readonly max?: number;
            readonly len?: number;
            readonly enum?: readonly (string | number | boolean)[];
            readonly whitespace?: boolean;
            readonly fields?: {
                readonly [x: string]: {
                    readonly type?: import("async-validator").RuleType;
                    readonly required?: boolean;
                    readonly pattern?: string | RegExp;
                    readonly min?: number;
                    readonly max?: number;
                    readonly len?: number;
                    readonly enum?: readonly (string | number | boolean)[];
                    readonly whitespace?: boolean;
                    readonly fields?: any;
                    readonly options?: {
                        readonly suppressWarning?: boolean;
                        readonly suppressValidatorError?: boolean;
                        readonly first?: boolean;
                        readonly firstFields?: boolean | readonly string[];
                        readonly messages?: {
                            readonly default?: string | ((...args: unknown[]) => string);
                            readonly required?: string | ((args_0: string) => string);
                            readonly enum?: string | ((args_0: string, args_1: string) => string);
                            readonly whitespace?: string | ((args_0: string) => string);
                            readonly date?: {
                                readonly format?: string | ((...args: unknown[]) => string);
                                readonly parse?: string | ((...args: unknown[]) => string);
                                readonly invalid?: string | ((...args: unknown[]) => string);
                            };
                            readonly types?: {
                                readonly string?: string | ((args_0: string, args_1: string) => string);
                                readonly method?: string | ((args_0: string, args_1: string) => string);
                                readonly array?: string | ((args_0: string, args_1: string) => string);
                                readonly object?: string | ((args_0: string, args_1: string) => string);
                                readonly number?: string | ((args_0: string, args_1: string) => string);
                                readonly date?: string | ((args_0: string, args_1: string) => string);
                                readonly boolean?: string | ((args_0: string, args_1: string) => string);
                                readonly integer?: string | ((args_0: string, args_1: string) => string);
                                readonly float?: string | ((args_0: string, args_1: string) => string);
                                readonly regexp?: string | ((args_0: string, args_1: string) => string);
                                readonly email?: string | ((args_0: string, args_1: string) => string);
                                readonly url?: string | ((args_0: string, args_1: string) => string);
                                readonly hex?: string | ((args_0: string, args_1: string) => string);
                            };
                            readonly string?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly number?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly array?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly pattern?: {
                                readonly mismatch?: string | ((args_0: string, args_1: any, args_2: string | RegExp) => string);
                            };
                        };
                        readonly keys?: readonly string[];
                        readonly error?: (rule: import("async-validator").InternalRuleItem, message: string) => import("async-validator").ValidateError;
                    };
                    readonly defaultField?: any | readonly any[];
                    readonly transform?: (value: any) => any;
                    readonly message?: string | ((a?: string) => string);
                    readonly asyncValidator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | Promise<void>;
                    readonly validator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | import("async-validator").SyncValidateResult;
                } | readonly {
                    readonly type?: import("async-validator").RuleType;
                    readonly required?: boolean;
                    readonly pattern?: string | RegExp;
                    readonly min?: number;
                    readonly max?: number;
                    readonly len?: number;
                    readonly enum?: readonly (string | number | boolean)[];
                    readonly whitespace?: boolean;
                    readonly fields?: any;
                    readonly options?: {
                        readonly suppressWarning?: boolean;
                        readonly suppressValidatorError?: boolean;
                        readonly first?: boolean;
                        readonly firstFields?: boolean | readonly string[];
                        readonly messages?: {
                            readonly default?: string | ((...args: unknown[]) => string);
                            readonly required?: string | ((args_0: string) => string);
                            readonly enum?: string | ((args_0: string, args_1: string) => string);
                            readonly whitespace?: string | ((args_0: string) => string);
                            readonly date?: {
                                readonly format?: string | ((...args: unknown[]) => string);
                                readonly parse?: string | ((...args: unknown[]) => string);
                                readonly invalid?: string | ((...args: unknown[]) => string);
                            };
                            readonly types?: {
                                readonly string?: string | ((args_0: string, args_1: string) => string);
                                readonly method?: string | ((args_0: string, args_1: string) => string);
                                readonly array?: string | ((args_0: string, args_1: string) => string);
                                readonly object?: string | ((args_0: string, args_1: string) => string);
                                readonly number?: string | ((args_0: string, args_1: string) => string);
                                readonly date?: string | ((args_0: string, args_1: string) => string);
                                readonly boolean?: string | ((args_0: string, args_1: string) => string);
                                readonly integer?: string | ((args_0: string, args_1: string) => string);
                                readonly float?: string | ((args_0: string, args_1: string) => string);
                                readonly regexp?: string | ((args_0: string, args_1: string) => string);
                                readonly email?: string | ((args_0: string, args_1: string) => string);
                                readonly url?: string | ((args_0: string, args_1: string) => string);
                                readonly hex?: string | ((args_0: string, args_1: string) => string);
                            };
                            readonly string?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly number?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly array?: {
                                readonly len?: string | ((args_0: string, args_1: number) => string);
                                readonly min?: string | ((args_0: string, args_1: number) => string);
                                readonly max?: string | ((args_0: string, args_1: number) => string);
                                readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                            };
                            readonly pattern?: {
                                readonly mismatch?: string | ((args_0: string, args_1: any, args_2: string | RegExp) => string);
                            };
                        };
                        readonly keys?: readonly string[];
                        readonly error?: (rule: import("async-validator").InternalRuleItem, message: string) => import("async-validator").ValidateError;
                    };
                    readonly defaultField?: any | readonly any[];
                    readonly transform?: (value: any) => any;
                    readonly message?: string | ((a?: string) => string);
                    readonly asyncValidator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | Promise<void>;
                    readonly validator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | import("async-validator").SyncValidateResult;
                }[];
            };
            readonly options?: {
                readonly suppressWarning?: boolean;
                readonly suppressValidatorError?: boolean;
                readonly first?: boolean;
                readonly firstFields?: boolean | readonly string[];
                readonly messages?: {
                    readonly default?: string | ((...args: unknown[]) => string);
                    readonly required?: string | ((args_0: string) => string);
                    readonly enum?: string | ((args_0: string, args_1: string) => string);
                    readonly whitespace?: string | ((args_0: string) => string);
                    readonly date?: {
                        readonly format?: string | ((...args: unknown[]) => string);
                        readonly parse?: string | ((...args: unknown[]) => string);
                        readonly invalid?: string | ((...args: unknown[]) => string);
                    };
                    readonly types?: {
                        readonly string?: string | ((args_0: string, args_1: string) => string);
                        readonly method?: string | ((args_0: string, args_1: string) => string);
                        readonly array?: string | ((args_0: string, args_1: string) => string);
                        readonly object?: string | ((args_0: string, args_1: string) => string);
                        readonly number?: string | ((args_0: string, args_1: string) => string);
                        readonly date?: string | ((args_0: string, args_1: string) => string);
                        readonly boolean?: string | ((args_0: string, args_1: string) => string);
                        readonly integer?: string | ((args_0: string, args_1: string) => string);
                        readonly float?: string | ((args_0: string, args_1: string) => string);
                        readonly regexp?: string | ((args_0: string, args_1: string) => string);
                        readonly email?: string | ((args_0: string, args_1: string) => string);
                        readonly url?: string | ((args_0: string, args_1: string) => string);
                        readonly hex?: string | ((args_0: string, args_1: string) => string);
                    };
                    readonly string?: {
                        readonly len?: string | ((args_0: string, args_1: number) => string);
                        readonly min?: string | ((args_0: string, args_1: number) => string);
                        readonly max?: string | ((args_0: string, args_1: number) => string);
                        readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                    };
                    readonly number?: {
                        readonly len?: string | ((args_0: string, args_1: number) => string);
                        readonly min?: string | ((args_0: string, args_1: number) => string);
                        readonly max?: string | ((args_0: string, args_1: number) => string);
                        readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                    };
                    readonly array?: {
                        readonly len?: string | ((args_0: string, args_1: number) => string);
                        readonly min?: string | ((args_0: string, args_1: number) => string);
                        readonly max?: string | ((args_0: string, args_1: number) => string);
                        readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                    };
                    readonly pattern?: {
                        readonly mismatch?: string | ((args_0: string, args_1: any, args_2: string | RegExp) => string);
                    };
                };
                readonly keys?: readonly string[];
                readonly error?: (rule: import("async-validator").InternalRuleItem, message: string) => import("async-validator").ValidateError;
            };
            readonly defaultField?: {
                readonly type?: import("async-validator").RuleType;
                readonly required?: boolean;
                readonly pattern?: string | RegExp;
                readonly min?: number;
                readonly max?: number;
                readonly len?: number;
                readonly enum?: readonly (string | number | boolean)[];
                readonly whitespace?: boolean;
                readonly fields?: any;
                readonly options?: {
                    readonly suppressWarning?: boolean;
                    readonly suppressValidatorError?: boolean;
                    readonly first?: boolean;
                    readonly firstFields?: boolean | readonly string[];
                    readonly messages?: {
                        readonly default?: string | ((...args: unknown[]) => string);
                        readonly required?: string | ((args_0: string) => string);
                        readonly enum?: string | ((args_0: string, args_1: string) => string);
                        readonly whitespace?: string | ((args_0: string) => string);
                        readonly date?: {
                            readonly format?: string | ((...args: unknown[]) => string);
                            readonly parse?: string | ((...args: unknown[]) => string);
                            readonly invalid?: string | ((...args: unknown[]) => string);
                        };
                        readonly types?: {
                            readonly string?: string | ((args_0: string, args_1: string) => string);
                            readonly method?: string | ((args_0: string, args_1: string) => string);
                            readonly array?: string | ((args_0: string, args_1: string) => string);
                            readonly object?: string | ((args_0: string, args_1: string) => string);
                            readonly number?: string | ((args_0: string, args_1: string) => string);
                            readonly date?: string | ((args_0: string, args_1: string) => string);
                            readonly boolean?: string | ((args_0: string, args_1: string) => string);
                            readonly integer?: string | ((args_0: string, args_1: string) => string);
                            readonly float?: string | ((args_0: string, args_1: string) => string);
                            readonly regexp?: string | ((args_0: string, args_1: string) => string);
                            readonly email?: string | ((args_0: string, args_1: string) => string);
                            readonly url?: string | ((args_0: string, args_1: string) => string);
                            readonly hex?: string | ((args_0: string, args_1: string) => string);
                        };
                        readonly string?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly number?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly array?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly pattern?: {
                            readonly mismatch?: string | ((args_0: string, args_1: any, args_2: string | RegExp) => string);
                        };
                    };
                    readonly keys?: readonly string[];
                    readonly error?: (rule: import("async-validator").InternalRuleItem, message: string) => import("async-validator").ValidateError;
                };
                readonly defaultField?: any | readonly any[];
                readonly transform?: (value: any) => any;
                readonly message?: string | ((a?: string) => string);
                readonly asyncValidator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | Promise<void>;
                readonly validator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | import("async-validator").SyncValidateResult;
            } | readonly {
                readonly type?: import("async-validator").RuleType;
                readonly required?: boolean;
                readonly pattern?: string | RegExp;
                readonly min?: number;
                readonly max?: number;
                readonly len?: number;
                readonly enum?: readonly (string | number | boolean)[];
                readonly whitespace?: boolean;
                readonly fields?: any;
                readonly options?: {
                    readonly suppressWarning?: boolean;
                    readonly suppressValidatorError?: boolean;
                    readonly first?: boolean;
                    readonly firstFields?: boolean | readonly string[];
                    readonly messages?: {
                        readonly default?: string | ((...args: unknown[]) => string);
                        readonly required?: string | ((args_0: string) => string);
                        readonly enum?: string | ((args_0: string, args_1: string) => string);
                        readonly whitespace?: string | ((args_0: string) => string);
                        readonly date?: {
                            readonly format?: string | ((...args: unknown[]) => string);
                            readonly parse?: string | ((...args: unknown[]) => string);
                            readonly invalid?: string | ((...args: unknown[]) => string);
                        };
                        readonly types?: {
                            readonly string?: string | ((args_0: string, args_1: string) => string);
                            readonly method?: string | ((args_0: string, args_1: string) => string);
                            readonly array?: string | ((args_0: string, args_1: string) => string);
                            readonly object?: string | ((args_0: string, args_1: string) => string);
                            readonly number?: string | ((args_0: string, args_1: string) => string);
                            readonly date?: string | ((args_0: string, args_1: string) => string);
                            readonly boolean?: string | ((args_0: string, args_1: string) => string);
                            readonly integer?: string | ((args_0: string, args_1: string) => string);
                            readonly float?: string | ((args_0: string, args_1: string) => string);
                            readonly regexp?: string | ((args_0: string, args_1: string) => string);
                            readonly email?: string | ((args_0: string, args_1: string) => string);
                            readonly url?: string | ((args_0: string, args_1: string) => string);
                            readonly hex?: string | ((args_0: string, args_1: string) => string);
                        };
                        readonly string?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly number?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly array?: {
                            readonly len?: string | ((args_0: string, args_1: number) => string);
                            readonly min?: string | ((args_0: string, args_1: number) => string);
                            readonly max?: string | ((args_0: string, args_1: number) => string);
                            readonly range?: string | ((args_0: string, args_1: number, args_2: number) => string);
                        };
                        readonly pattern?: {
                            readonly mismatch?: string | ((args_0: string, args_1: any, args_2: string | RegExp) => string);
                        };
                    };
                    readonly keys?: readonly string[];
                    readonly error?: (rule: import("async-validator").InternalRuleItem, message: string) => import("async-validator").ValidateError;
                };
                readonly defaultField?: any | readonly any[];
                readonly transform?: (value: any) => any;
                readonly message?: string | ((a?: string) => string);
                readonly asyncValidator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | Promise<void>;
                readonly validator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | import("async-validator").SyncValidateResult;
            }[];
            readonly transform?: (value: any) => any;
            readonly message?: string | ((a?: string) => string);
            readonly asyncValidator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | Promise<void>;
            readonly validator?: (rule: import("async-validator").InternalRuleItem, value: any, callback: (error?: string | Error) => void, source: import("async-validator").Values, options: import("async-validator").ValidateOption) => void | import("async-validator").SyncValidateResult;
        }[];
    };
    baseUrlOptions: SelectOption[];
    settings: import("vue").ComputedRef<{
        [key: string]: string;
    }>;
    publicPlugins: import("vue").ComputedRef<PublicPlugin[]>;
    activePublicPlugin: import("vue").ComputedRef<PublicPlugin>;
    activePublicPluginInfo: import("vue").ComputedRef<PublicPluginInfo>;
    allPluginDictByFullName: import("vue").ComputedRef<{
        [key: string]: CPlugin;
    }>;
    installType: import("vue").ComputedRef<string>;
    goproxyOptions: SelectOption[];
    getNewForm: DefaultFormFunc<{} | CNode> | DefaultFormFunc<{} | Project> | DefaultFormFunc<{} | Spider> | DefaultFormFunc<{} | Task> | DefaultFormFunc<{} | Tag> | DefaultFormFunc<{} | DataCollection> | DefaultFormFunc<{} | Schedule> | DefaultFormFunc<{} | User> | DefaultFormFunc<{} | Token> | DefaultFormFunc<{} | CPlugin> | DefaultFormFunc<{} | Git> | DefaultFormFunc<{} | NotificationSetting> | DefaultFormFunc<{} | DataSource> | DefaultFormFunc<{} | Environment>;
    getNewFormList: () => any[];
    form: import("vue").ComputedRef<BaseModel>;
    formRef: import("vue").Ref<any>;
    isSelectiveForm: import("vue").ComputedRef<boolean>;
    selectedFormFields: import("vue").ComputedRef<string[]>;
    formList: import("vue").ComputedRef<BaseModel[]>;
    isBatchForm: import("vue").ComputedRef<boolean>;
    validateForm: () => Promise<any>;
    resetForm: () => void;
    isFormItemDisabled: (prop: string) => boolean;
    activeDialogKey: import("vue").ComputedRef<DialogKey>;
    createEditDialogTabName: import("vue").ComputedRef<CreateEditTabName>;
    createEditDialogVisible: import("vue").ComputedRef<boolean>;
    allListSelectOptions: import("vue").ComputedRef<SelectOption[]>;
    allListSelectOptionsWithEmpty: import("vue").ComputedRef<SelectOption[]>;
    allDict: import("vue").ComputedRef<Map<string, BaseModel>>;
    allTags: import("vue").ComputedRef<string[]>;
    confirmDisabled: import("vue").ComputedRef<boolean>;
    confirmLoading: import("vue").ComputedRef<boolean>;
    setConfirmLoading: (value: boolean) => void;
    actionFunctions: CreateEditDialogActionFunctions;
    onAdd: (index: number) => void;
    onClone: (index: number) => void;
    onDelete: (index: number) => void;
    onFieldChange: (rowIndex: number, prop: string, value: any) => void;
    onFieldRegister: (rowIndex: number, prop: string, formRef: import("vue").Ref<any>) => void;
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
