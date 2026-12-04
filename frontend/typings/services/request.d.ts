import { AxiosRequestConfig, AxiosResponse } from 'axios';
import { Router } from 'vue-router';
export declare const initRequest: (router?: Router) => void;
declare const useRequest: () => {
    request: <R = any>(opts: AxiosRequestConfig) => Promise<R>;
    get: <T = any, R_1 = ResponseWithData<T>, PM = any>(url: string, params?: PM, opts?: AxiosRequestConfig) => Promise<R_1>;
    post: <T_1 = any, R_2 = ResponseWithData<T_1>, PM_1 = any>(url: string, data?: T_1, params?: PM_1, opts?: AxiosRequestConfig) => Promise<R_2>;
    put: <T_2 = any, R_3 = ResponseWithData<T_2>, PM_2 = any>(url: string, data?: T_2, params?: PM_2, opts?: AxiosRequestConfig) => Promise<R_3>;
    del: <T_3 = any, R_4 = ResponseWithData<T_3>, PM_3 = any>(url: string, data?: T_3, params?: PM_3, opts?: AxiosRequestConfig) => Promise<R_4>;
    getList: <T_4 = any>(url: string, params?: ListRequestParams, opts?: AxiosRequestConfig) => Promise<ResponseWithListData<any>>;
    getAll: <T_5 = any>(url: string, opts?: AxiosRequestConfig) => Promise<ResponseWithListData<any>>;
    postList: <T_6 = any, R_5 = ResponseWithListData<any>, PM_4 = any>(url: string, data?: T_6[], params?: PM_4, opts?: AxiosRequestConfig) => Promise<R_5>;
    putList: <T_7 = any, R_6 = Response, PM_5 = any>(url: string, data?: BatchRequestPayloadWithJsonStringData, params?: PM_5, opts?: AxiosRequestConfig) => Promise<R_6>;
    delList: <T_8 = any, R_7 = Response, PM_6 = any>(url: string, data?: BatchRequestPayload, params?: PM_6, opts?: AxiosRequestConfig) => Promise<R_7>;
    requestRaw: <R_8 = any>(opts: AxiosRequestConfig) => Promise<AxiosResponse>;
    getRaw: <T_9 = any, PM_7 = any>(url: string, params?: PM_7, opts?: AxiosRequestConfig) => Promise<AxiosResponse>;
};
export default useRequest;
