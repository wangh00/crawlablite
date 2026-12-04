<template>
  <component :is="icon" class="ui-icon" :size="size" :stroke-width="1.75" aria-hidden="true" focusable="false"/>
</template>

<script setup lang="ts">
// Real, tree-shaken Lucide icons; no custom paths or new icon font.
import {computed} from 'vue';
import {
  BookOpen, Bot, CalendarClock, ChevronDown, ChevronRight, ChevronsUpDown,
  Database, Folder, FolderOpen, KeyRound, Layers, LayoutDashboard,
  ListTodo, Moon, Sun, PanelLeft, Plus, RefreshCw, Search, Server, Settings2, UserRound, Users,
  Workflow, GripVertical, Minus, Maximize, Hand, FileText, ExternalLink, Play, X, CircleHelp, Wrench, FileSpreadsheet, Upload, Download,
} from 'lucide-vue-next';

const props = withDefaults(defineProps<{name: string; size?: number}>(), {size: 18});
const icons = {
  'book-open': BookOpen, bot: Bot, 'calendar-clock': CalendarClock,
  'chevron-down': ChevronDown, 'chevron-right': ChevronRight, 'chevrons-up-down': ChevronsUpDown,
  database: Database, folder: Folder, 'folder-open': FolderOpen, 'key-round': KeyRound,
  layers: Layers, 'layout-dashboard': LayoutDashboard, 'list-todo': ListTodo,
  'panel-left': PanelLeft, plus: Plus, refresh: RefreshCw, search: Search,
  server: Server, settings: Settings2, user: UserRound, users: Users,
  sun: Sun, moon: Moon,
  workflow: Workflow, grip: GripVertical, minus: Minus, maximize: Maximize, hand: Hand,
  'file-text': FileText, 'external-link': ExternalLink, play: Play, x: X, help: CircleHelp,
  wrench: Wrench, spreadsheet: FileSpreadsheet, upload: Upload, download: Download,
};
const icon = computed(() => icons[props.name as keyof typeof icons] || Layers);
</script>

<style scoped>
.ui-icon{display:inline-block;flex-shrink:0;vertical-align:middle}
</style>
