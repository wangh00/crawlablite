export const initUmeng = async () => {};
export const getEventParamsWrapped = (params?: TrackEventParams): TrackEventParamsWrapped => {
  const result: TrackEventParamsWrapped = {};
  Object.entries(params || {}).forEach(([key, value]) => result[key] = typeof value === 'function' ? value() : value);
  return result;
};
export const sendEvent = (_code: string, _params?: TrackEventParams, _type?: TrackEventType) => {};
export const wrapTrack = (_payload: TrackSendEventPayload, func: Function) => func();
