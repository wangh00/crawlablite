import {computed, onBeforeUnmount, onMounted, ref, watch, type Ref} from 'vue';

// One persistent layer follows the actual visible menu item, including nested
// routes, scrolling, collapse, locale changes and permission-filtered menus.
export function useSlidingNavigation(host: Ref<HTMLElement | undefined>, dependencies: () => unknown[]) {
  const ready = ref(false), visible = ref(false);
  const box = ref({x: 0, y: 0, width: 0, height: 0});
  let frame = 0, readyFrame = 0, disposed = false;
  let resize: ResizeObserver | undefined, mutation: MutationObserver | undefined;
  const measure = () => {
    frame = 0;
    if (disposed || !host.value) return;
    const parent = host.value;
    const selected = Array.from(parent.querySelectorAll<HTMLElement>('.el-menu-item.is-active'))
      .find(item => item.getBoundingClientRect().height > 0);
    if (!selected) { visible.value = false; return; }
    const a = parent.getBoundingClientRect(), b = selected.getBoundingClientRect();
    box.value = {x: b.left - a.left + parent.scrollLeft - parent.clientLeft,
      y: b.top - a.top + parent.scrollTop - parent.clientTop, width: b.width, height: b.height};
    visible.value = true;
    if (!ready.value && !readyFrame) readyFrame = requestAnimationFrame(() => {readyFrame = 0; if (!disposed) ready.value = true;});
  };
  const schedule = () => {if (!disposed && !frame) frame = requestAnimationFrame(measure);};
  const stopWatch = watch(dependencies, schedule, {deep: true, flush: 'post'});
  onMounted(() => {
    schedule();
    const parent = host.value, menu = parent?.querySelector('.el-menu');
    if (!parent) return;
    resize = new ResizeObserver(schedule);
    resize.observe(parent);
    if (menu) {
      resize.observe(menu);
      mutation = new MutationObserver(schedule);
      mutation.observe(menu, {subtree: true, childList: true, attributes: true, attributeFilter: ['class']});
    }
    window.addEventListener('resize', schedule);
  });
  onBeforeUnmount(() => {
    disposed = true; stopWatch(); resize?.disconnect(); mutation?.disconnect();
    window.removeEventListener('resize', schedule);
    cancelAnimationFrame(frame); cancelAnimationFrame(readyFrame);
  });
  const indicatorStyle = computed(() => ({transform: `translate3d(${box.value.x}px, ${box.value.y}px, 0)`,
    width: `${box.value.width}px`, height: `${box.value.height}px`, visibility: visible.value ? 'visible' : 'hidden'}));
  return {indicatorStyle, indicatorReady: ready};
}
