export declare const initUmeng: () => Promise<void>;
export declare const getEventParamsWrapped: (eventParams?: TrackEventParams) => TrackEventParamsWrapped;
export declare const sendEvent: (eventCode: string, eventParams?: TrackEventParams, eventType?: TrackEventType) => void;
export declare const wrapTrack: (payload: TrackSendEventPayload, func: Function) => void;
