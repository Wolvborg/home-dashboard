<script setup>
import { Monitor, Sun, Moon } from 'lucide-vue-next';
import { useTheme } from '@/composables/useTheme';

defineProps({
  title: { type: String, default: 'Home Dashboard' },
});

const { theme } = useTheme();

const options = [
  { value: 'system', label: 'System theme', icon: Monitor },
  { value: 'light', label: 'Light theme', icon: Sun },
  { value: 'dark', label: 'Dark theme', icon: Moon },
];
</script>

<template>
  <header
    class="sticky top-0 z-10 flex h-14 items-center justify-between border-b border-border bg-surface/80 px-4 backdrop-blur sm:px-6"
  >
    <h1 class="text-lg font-semibold tracking-tight text-foreground">
      {{ title }}
    </h1>

    <div
      role="radiogroup"
      aria-label="Colour theme"
      class="flex items-center gap-1 rounded-lg border border-border bg-background p-1"
    >
      <button
        v-for="opt in options"
        :key="opt.value"
        type="button"
        role="radio"
        :aria-checked="theme === opt.value"
        :aria-label="opt.label"
        :title="opt.label"
        class="grid size-8 place-items-center rounded-md transition-colors focus-visible:outline-2 focus-visible:outline-primary"
        :class="
          theme === opt.value
            ? 'bg-primary text-primary-foreground shadow-sm'
            : 'text-muted hover:bg-surface hover:text-foreground'
        "
        @click="theme = opt.value"
      >
        <component :is="opt.icon" class="size-4" aria-hidden="true" />
      </button>
    </div>
  </header>
</template>
