import type {RouteLocationNormalizedLoaded} from 'vue-router';

// Animate actual view changes, not query filters, entity IDs or nested tab changes
// in the parent layout. Preserve the router's existing component-reuse behavior.
export function getRouteMotionKey(route: RouteLocationNormalizedLoaded, depth: number): string {
  const record = route.matched[depth];
  return String(record?.name ?? record?.path ?? route.path);
}
