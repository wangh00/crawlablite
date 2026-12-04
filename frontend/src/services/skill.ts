import {onBeforeUnmount, ref, watch} from 'vue';
import useRequest from '@/services/request';

export type SkillName = 'crawlablite-adapt' | 'crawlablite-control';

// Authenticated, on-demand downloads only. Shared by the guide and token help.
export function useSkillDownload(name: SkillName, active: () => boolean = () => true) {
  const {get} = useRequest();
  const busy = ref(false), failed = ref(false);
  let alive = true, generation = 0;
  watch(active, () => {generation++; failed.value = false;}, {flush: 'sync'});
  onBeforeUnmount(() => {alive = false; generation++;});

  async function download() {
    if (!alive || busy.value || !active()) return;
    busy.value = true;
    failed.value = false;
    const current = generation;
    const valid = () => alive && active() && generation === current;
    try {
      const data = await get<never, Blob>('/integrations/skill', {name}, {responseType: 'blob', timeout: 30000});
      if (!valid()) return;
      // A reverse proxy may return an HTML login page with status 200. Never
      // present that (or a JSON error) as a successfully downloaded ZIP file.
      if (!(data instanceof Blob) || data.size < 4 || data.size > 2 * 1024 * 1024) throw new Error('Invalid Skill package');
      const magic = new Uint8Array(await data.slice(0, 4).arrayBuffer());
      if (magic[0] !== 0x50 || magic[1] !== 0x4b || magic[2] !== 3 || magic[3] !== 4) throw new Error('Invalid Skill package');
      if (!valid()) return;
      const url = URL.createObjectURL(data);
      const link = document.createElement('a');
      try {
        link.href = url;
        link.download = name + '.zip';
        link.hidden = true;
        document.body.appendChild(link);
        link.click();
      } finally {
        link.remove();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
      }
    } catch {
      if (valid()) failed.value = true;
    } finally {
      if (alive) busy.value = false;
    }
  }
  return {busy, failed, download};
}
