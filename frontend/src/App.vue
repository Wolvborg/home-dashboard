<script setup lang="ts">
import AppHeader from '@/components/AppHeader.vue';
import AppTabs from '@/components/AppTabs.vue';
</script>

<template>
  <body class="bg-background text-foreground">
    <AppHeader />
    <AppTabs />
    <main class="p-4 sm:p-6 bg-surface"><RouterView /></main>
  </body>
</template>
