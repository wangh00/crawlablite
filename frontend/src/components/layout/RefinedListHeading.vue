<template>
  <header v-if="page" class="refined-list-heading">
    <h1>{{ t(page.title) }}</h1>
  </header>
</template>
<script setup lang="ts">
import {computed} from 'vue';
import {useRoute} from 'vue-router';
import {useI18n} from 'vue-i18n';
import {refinedPage} from '@/utils/refinedPage';
const route = useRoute();
const {t, locale} = useI18n();
const page = computed(() => refinedPage(route.path, String(locale.value)));
</script>
