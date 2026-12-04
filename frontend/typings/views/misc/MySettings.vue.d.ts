declare const _default: import("vue").DefineComponent<{}, {
    form: import("vue").Ref<{
        _id?: string;
        username?: string;
        password?: string;
        role?: string;
        email?: string;
    }>;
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
    ROLE_ADMIN: string;
    ROLE_NORMAL: string;
    onChangePassword: () => Promise<void>;
    onSave: () => Promise<void>;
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
}, {}, {}, {}, import("vue").ComponentOptionsMixin, import("vue").ComponentOptionsMixin, {}, string, import("vue").VNodeProps & import("vue").AllowedComponentProps & import("vue").ComponentCustomProps, Readonly<import("vue").ExtractPropTypes<{}>>, {}>;
export default _default;
