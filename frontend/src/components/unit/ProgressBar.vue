<script setup lang="ts">
import { type ProgressBarProps } from '@/types/props';

const {
  max = 100,
  showPercentage = false,
  color = 'blue',
  size = 'md',
  percentage,
} = defineProps<ProgressBarProps>();

const colorClasses: Record<NonNullable<ProgressBarProps['color']>, string> = {
  blue: 'bg-blue-600 dark:bg-blue-500',
  emerald: 'bg-emerald-600 dark:bg-emerald-500',
  amber: 'bg-amber-500 dark:bg-amber-400',
  rose: 'bg-rose-600 dark:bg-rose-500',
};

const sizeClasses: Record<NonNullable<ProgressBarProps['size']>, string> = {
  sm: 'h-1.5',
  md: 'h-2.5',
  lg: 'h-4',
};
</script>

<template>
  <div class="w-full">
    <!-- Optional Header Label & Percentage -->
    <div
      v-if="label || showPercentage"
      class="mb-1.5 flex items-center justify-between text-sm font-medium text-gray-700 dark:text-gray-200"
    >
      <span v-if="label">{{ label }}</span>
      <span v-if="showPercentage" class="ml-auto tabular-nums"> {{ percentage }}% </span>
    </div>

    <!-- Track -->
    <div
      role="progressbar"
      :aria-valuenow="percentage"
      aria-valuemin="0"
      :aria-valuemax="max"
      :aria-label="label || 'Progress'"
      :class="[
        'w-full overflow-hidden rounded-full bg-gray-200 dark:bg-gray-700',
        sizeClasses[size],
      ]"
    >
      <!-- Indicator -->
      <div
        class="h-full rounded-full transition-all duration-300 ease-out bg-primary"
        :style="{ width: `${percentage}%` }"
      />
    </div>
  </div>
</template>
