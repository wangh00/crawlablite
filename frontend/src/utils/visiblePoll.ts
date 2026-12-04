import { onMounted, onBeforeUnmount, ref, provide, inject, Ref } from 'vue';
// One serial poll per page. Hidden tabs do no work; becoming visible reads once.
// Request timeouts and read revisions belong to the caller.
export function useVisiblePoll(read: () => Promise<unknown>, delay: () => number | false, immediate = true) {
    let timer: ReturnType<typeof setTimeout> | undefined, disposed = false, running = false, rerun = false;
    const clear = () => {
        if (timer)
            clearTimeout(timer);
        timer = undefined;
    };
    const run = async () => {
        clear();
        if (disposed || document.hidden)
            return;
        if (running) {
            rerun = true;
            return;
        }
        running = true;
        try {
            await read();
        }
        catch { /* Retain the caller's last good data. */ }
        finally {
            running = false;
            if (disposed || document.hidden)
                return;
            const wait = delay();
            if (rerun) {
                rerun = false;
                void run();
            }
            else if (wait !== false)
                timer = setTimeout(run, Math.max(1000, wait));
        }
    };
    const visibility = () => {
        clear();
        if (!document.hidden)
            void run();
    };
    onMounted(() => {
        document.addEventListener('visibilitychange', visibility);
        if (immediate)
            void run();
        else {
            const wait = delay();
            if (wait !== false)
                timer = setTimeout(run, wait);
        }
    });
    onBeforeUnmount(() => { disposed = true; clear(); document.removeEventListener('visibilitychange', visibility); });
    return { refresh: run };
}
export function provideTaskClock() {
    const now = ref(Date.now());
    let timer: ReturnType<typeof setInterval> | undefined;
    const tick = () => {
        if (!document.hidden)
            now.value = Date.now();
    };
    provide('task-panel-now', now);
    onMounted(() => { timer = setInterval(tick, 5000); document.addEventListener('visibilitychange', tick); });
    onBeforeUnmount(() => {
        if (timer)
            clearInterval(timer);
        document.removeEventListener('visibilitychange', tick);
    });
    return now;
}
export const useTaskClock = () => inject<Ref<number>>('task-panel-now', ref(Date.now()));
