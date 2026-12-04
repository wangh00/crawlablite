declare const _default: import("vue").DefineComponent<{}, {
    options: import("vue").Ref<{
        [x: string]: any;
        search?: {
            bottom?: boolean;
        };
        value?: any;
        mode?: any;
        theme?: string;
        indentUnit?: number;
        smartIndent?: boolean;
        tabSize?: number;
        indentWithTabs?: boolean;
        electricChars?: boolean;
        rtlMoveVisually?: boolean;
        keyMap?: string;
        extraKeys?: string | import("codemirror").KeyMap;
        lineWrapping?: boolean;
        lineNumbers?: boolean;
        firstLineNumber?: number;
        lineNumberFormatter?: (line: number) => string;
        gutters?: string[];
        foldGutter?: boolean;
        fixedGutter?: boolean;
        scrollbarStyle?: string;
        coverGutterNextToScrollbar?: boolean;
        inputStyle?: import("codemirror").InputStyle;
        readOnly?: any;
        screenReaderLabel?: string;
        showCursorWhenSelecting?: boolean;
        lineWiseCopyCut?: boolean;
        pasteLinesPerSelection?: boolean;
        selectionsMayTouch?: boolean;
        undoDepth?: number;
        historyEventDelay?: number;
        tabindex?: number;
        autofocus?: boolean;
        dragDrop?: boolean;
        allowDropFileTypes?: string[];
        onDragEvent?: (instance: import("codemirror").Editor, event: DragEvent) => boolean;
        onKeyEvent?: (instance: import("codemirror").Editor, event: KeyboardEvent) => boolean;
        cursorBlinkRate?: number;
        cursorScrollMargin?: number;
        cursorHeight?: number;
        resetSelectionOnContextMenu?: boolean;
        workTime?: number;
        workDelay?: number;
        pollInterval?: number;
        flattenSpans?: boolean;
        addModeClass?: boolean;
        maxHighlightLength?: number;
        viewportMargin?: number;
        spellcheck?: boolean;
        autocorrect?: boolean;
        autocapitalize?: boolean;
        lint?: boolean | import("codemirror").Linter | import("codemirror").AsyncLinter | {
            async?: boolean;
            delay?: number;
            formatAnnotation?: (annotation: import("codemirror").Annotation) => import("codemirror").Annotation;
            getAnnotations?: import("codemirror").Linter | import("codemirror").AsyncLinter;
            hasGutters?: boolean;
            lintOnChange?: boolean;
            onUpdateLinting?: (annotationsNotSorted: import("codemirror").Annotation[], annotations: import("codemirror").Annotation[], codeMirror: import("codemirror").Editor) => void;
            options?: any;
            tooltips?: boolean | "gutter";
        };
        highlightSelectionMatches?: boolean | {
            minChars?: number;
            style?: string;
            trim?: boolean;
            showToken?: boolean | {
                exec: (string: string) => RegExpExecArray;
                test: (string: string) => boolean;
                readonly source: string;
                readonly global: boolean;
                readonly ignoreCase: boolean;
                readonly multiline: boolean;
                lastIndex: number;
                compile: () => RegExp;
                readonly flags: string;
                readonly sticky: boolean;
                readonly unicode: boolean;
                readonly dotAll: boolean;
                [Symbol.match]: (string: string) => RegExpMatchArray;
                [Symbol.replace]: {
                    (string: string, replaceValue: string): string;
                    (string: string, replacer: (substring: string, ...args: any[]) => string): string;
                };
                [Symbol.search]: (string: string) => number;
                [Symbol.split]: (string: string, limit?: number) => string[];
                [Symbol.matchAll]: (str: string) => IterableIterator<RegExpMatchArray>;
            };
            delay?: number;
            wordsOnly?: boolean;
            annotateScrollbar?: boolean;
        };
        matchTags?: boolean | {
            bothTags?: boolean;
        };
        matchBrackets?: boolean | {
            afterCursor?: boolean;
            strict?: boolean;
            maxScanLines?: number;
            maxScanLineLength?: number;
            maxHighlightLineLength?: number;
        };
        autoCloseBrackets?: string | boolean | {
            pairs?: string;
            closeBefore?: string;
            triples?: string;
            explode?: string;
            override?: boolean;
        };
        autoCloseTags?: boolean | {
            whenClosing?: boolean;
            whenOpening?: boolean;
            dontCloseTags?: string[];
            indentTags?: string[];
            emptyTags: string[];
        };
        showHint?: boolean;
        hintOptions?: {
            completeSingle?: boolean;
            hint?: import("codemirror").HintFunction | import("codemirror").AsyncHintFunction;
            alignWithWord?: boolean;
            closeCharacters?: {
                exec: (string: string) => RegExpExecArray;
                test: (string: string) => boolean;
                readonly source: string;
                readonly global: boolean;
                readonly ignoreCase: boolean;
                readonly multiline: boolean;
                lastIndex: number;
                compile: () => RegExp;
                readonly flags: string;
                readonly sticky: boolean;
                readonly unicode: boolean;
                readonly dotAll: boolean;
                [Symbol.match]: (string: string) => RegExpMatchArray;
                [Symbol.replace]: {
                    (string: string, replaceValue: string): string;
                    (string: string, replacer: (substring: string, ...args: any[]) => string): string;
                };
                [Symbol.search]: (string: string) => number;
                [Symbol.split]: (string: string, limit?: number) => string[];
                [Symbol.matchAll]: (str: string) => IterableIterator<RegExpMatchArray>;
            };
            closeOnUnfocus?: boolean;
            completeOnSingleClick?: boolean;
            container?: HTMLElement;
            customKeys?: {
                [key: string]: string | ((editor: import("codemirror").Editor, handle: import("codemirror").Handle) => void);
            };
            extraKeys?: {
                [key: string]: string | ((editor: import("codemirror").Editor, handle: import("codemirror").Handle) => void);
            };
        };
    }>;
    activeTabName: import("vue").Ref<string>;
    tabs: readonly {
        readonly name: string;
        readonly title: string;
    }[];
    optionNames: {
        readonly general: readonly string[];
        readonly edit: readonly string[];
        readonly indentation: readonly string[];
        readonly cursor: readonly string[];
    };
    visible: import("vue").ComputedRef<boolean>;
    themes: import("vue").ComputedRef<string[]>;
    onClose: () => void;
    onConfirm: () => void;
    onTabChange: (tabName: string) => void;
    getDefinitionDescription: (name: string) => string;
    getDefinitionTitle: (name: string) => string;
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
