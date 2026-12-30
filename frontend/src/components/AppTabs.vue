<script setup>
import { Cctv, Activity } from 'lucide-vue-next';

const tabs = [
  { to: '/stats', label: 'Stats', icon: Activity },

  { to: '/sensors', label: 'Sensors', icon: Cctv },
];
</script>

<template>
  <nav aria-label="Main" class="border-b border-border bg-surface px-4 py-3 sm:px-6">
    <ul
      class="flex w-full gap-1 rounded-xl border border-border bg-background p-1 sm:inline-flex sm:w-auto"
    >
      <li v-for="tab in tabs" :key="tab.to">
        <RouterLink
          :to="tab.to"
          class="flex items-center gap-2 rounded-lg px-4 py-2 text-sm font-medium text-muted transition-colors hover:bg-surface hover:text-foreground focus-visible:outline-2 focus-visible:outline-primary"
          active-class="!bg-primary !text-primary-foreground shadow-sm"
        >
          <component :is="tab.icon" class="size-4" aria-hidden="true" />
          {{ tab.label }}
        </RouterLink>
      </li>
    </ul>
  </nav>
</template>
