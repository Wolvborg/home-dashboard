<script setup lang="ts">
import { computed } from 'vue';
import { useEventStream } from '@/composables/useEventStream';
import type { Memory } from '@/types/stats';
import { toGb } from '@/utils/conversion';
import ProgressBar from '@/components/unit/ProgressBar.vue';

const { data: memory, status, error } = useEventStream<Memory>('/api/stats/stream', 'memory');

const memoryAvailable = computed<number>(() => {
  if (!memory.value?.total || !memory.value?.used) return 0;
  return memory.value?.total - memory.value?.used;
});

const memoryPercentage = computed(() => memory?.value?.percent ?? 0);
</script>

<template>
  <div class="mx-auto grid max-w-6xl grid-cols-1 gap-4 md:grid-cols-2">
    <!-- System: first on mobile, right column on desktop -->
    <section class="rounded-xl border border-border bg-surface p-4 sm:p-5 md:order-2">
      <h2 class="mb-4 text-sm font-semibold uppercase tracking-wide text-muted">System</h2>

      <dl class="grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
        <div>
          <dt class="text-muted">Hostname</dt>
          <dd class="font-medium">home</dd>
        </div>
        <div>
          <dt class="text-muted">Uptime</dt>
          <dd class="font-medium">3d 4h 12m</dd>
        </div>
        <div>
          <dt class="text-muted">OS</dt>
          <dd class="font-medium">Ubuntu 24.04</dd>
        </div>
        <div>
          <dt class="text-muted">Kernel</dt>
          <dd class="truncate font-medium">6.8.0-50</dd>
        </div>
        <div class="col-span-2">
          <dt class="text-muted">CPU</dt>
          <dd class="truncate font-medium">Intel Core i5-7200U · 4 cores</dd>
        </div>
      </dl>

      <div class="mt-5">
        <div class="mb-1.5 flex justify-between text-sm">
          <span class="text-muted">CPU usage</span>
          <span class="font-semibold tabular-nums">23%</span>
        </div>
        <div class="h-2 overflow-hidden rounded-full bg-border">
          <div class="h-full w-[23%] rounded-full bg-primary"></div>
        </div>
        <p class="mt-2 text-xs text-muted">Load: 0.42 · 0.51 · 0.38</p>
      </div>
    </section>

    <!-- Memory: left column on desktop -->
    <section class="rounded-xl border border-border bg-surface p-4 sm:p-5 md:order-1">
      <h2 class="mb-4 text-sm font-semibold uppercase tracking-wide text-muted">Memory</h2>

      <div class="flex items-baseline gap-2">
        <span class="text-3xl font-semibold tabular-nums">{{ toGb(memory?.used) }}</span>
        <span class="text-sm text-muted">of {{ toGb(memory?.total) }} GB used</span>
      </div>

      <div class="mt-3">
        <ProgressBar :percentage="memoryPercentage" />
      </div>

      <dl class="mt-5 grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
        <div>
          <dt class="text-muted">Available</dt>
          <dd class="font-medium tabular-nums">{{ toGb(memoryAvailable) }} GB</dd>
        </div>
        <div>
          <dt class="text-muted">Used</dt>
          <dd class="font-medium tabular-nums">{{ memory?.percent.toPrecision(3) }}%</dd>
        </div>
        <div>
          <dt class="text-muted">Swap</dt>
          <dd class="font-medium tabular-nums">
            {{ toGb(memory?.swap?.used) }} / {{ toGb(memory?.swap?.total) }} GB
          </dd>
        </div>
        <div>
          <dt class="text-muted">Cached</dt>
          <dd class="font-medium tabular-nums">{{ toGb(memory?.cached) }} GB</dd>
        </div>
      </dl>
    </section>

    <!-- Network -->
    <section class="rounded-xl border border-border bg-surface p-4 sm:p-5 md:order-3">
      <h2 class="mb-4 text-sm font-semibold uppercase tracking-wide text-muted">Network</h2>

      <ul class="space-y-3">
        <li class="rounded-lg border border-border bg-background p-3">
          <div class="flex items-center justify-between gap-2">
            <div class="flex min-w-0 items-center gap-2">
              <span class="size-2 shrink-0 rounded-full bg-primary"></span>
              <span class="truncate font-medium">eth0</span>
              <span class="rounded bg-surface px-1.5 py-0.5 text-xs text-muted">Ethernet</span>
            </div>
            <span class="text-xs font-medium text-primary">Active</span>
          </div>
          <dl class="mt-3 grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
            <div>
              <dt class="text-xs text-muted">IPv4</dt>
              <dd class="font-mono text-xs">192.168.1.8</dd>
            </div>
            <div>
              <dt class="text-xs text-muted">IPv6</dt>
              <dd class="truncate font-mono text-xs">fe80::215:5dff:fe96</dd>
            </div>
            <div>
              <dt class="text-xs text-muted">↓ Download</dt>
              <dd class="font-medium tabular-nums">12.4 Mbps</dd>
            </div>
            <div>
              <dt class="text-xs text-muted">↑ Upload</dt>
              <dd class="font-medium tabular-nums">1.8 Mbps</dd>
            </div>
          </dl>
        </li>

        <li class="rounded-lg border border-border bg-background p-3">
          <div class="flex items-center justify-between gap-2">
            <div class="flex min-w-0 items-center gap-2">
              <span class="size-2 shrink-0 rounded-full bg-primary"></span>
              <span class="truncate font-medium">wlan0</span>
              <span class="rounded bg-surface px-1.5 py-0.5 text-xs text-muted">Wi-Fi</span>
            </div>
            <span class="truncate text-xs text-muted">HomeNet_5G</span>
          </div>
          <dl class="mt-3 grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
            <div>
              <dt class="text-xs text-muted">IPv4</dt>
              <dd class="font-mono text-xs">192.168.1.9</dd>
            </div>
            <div>
              <dt class="text-xs text-muted">IPv6</dt>
              <dd class="truncate font-mono text-xs">—</dd>
            </div>
            <div>
              <dt class="text-xs text-muted">↓ Download</dt>
              <dd class="font-medium tabular-nums">0.2 Mbps</dd>
            </div>
            <div>
              <dt class="text-xs text-muted">↑ Upload</dt>
              <dd class="font-medium tabular-nums">0.1 Mbps</dd>
            </div>
          </dl>
        </li>
      </ul>
    </section>

    <!-- Disk -->
    <section class="rounded-xl border border-border bg-surface p-4 sm:p-5 md:order-4">
      <h2 class="mb-4 text-sm font-semibold uppercase tracking-wide text-muted">Disk</h2>

      <ul class="space-y-4">
        <li>
          <div class="mb-1.5 flex items-baseline justify-between gap-2 text-sm">
            <span class="truncate font-mono">/</span>
            <span class="shrink-0 tabular-nums text-muted">112 / 228 GB</span>
          </div>
          <div class="h-2 overflow-hidden rounded-full bg-border">
            <div class="h-full w-[49%] rounded-full bg-primary"></div>
          </div>
          <div class="mt-1.5 flex justify-between text-xs text-muted tabular-nums">
            <span>R 1.2 MB/s · W 0.4 MB/s</span>
            <span>49%</span>
          </div>
        </li>

        <li>
          <div class="mb-1.5 flex items-baseline justify-between gap-2 text-sm">
            <span class="truncate font-mono">/mnt/recordings</span>
            <span class="shrink-0 tabular-nums text-muted">820 / 931 GB</span>
          </div>
          <div class="h-2 overflow-hidden rounded-full bg-border">
            <div class="h-full w-[88%] rounded-full bg-secondary"></div>
          </div>
          <div class="mt-1.5 flex justify-between text-xs text-muted tabular-nums">
            <span>R 0 MB/s · W 3.1 MB/s</span>
            <span>88%</span>
          </div>
        </li>
      </ul>
    </section>

    <!-- Processes: full width -->
    <section class="rounded-xl border border-border bg-surface md:order-5 md:col-span-2">
      <div class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between sm:p-5">
        <h2 class="text-sm font-semibold uppercase tracking-wide text-muted">
          Processes <span class="ml-1 normal-case tracking-normal">(214)</span>
        </h2>
        <input
          type="search"
          placeholder="Search by name or user"
          class="h-10 w-full rounded-lg border border-border bg-background px-3 text-sm placeholder:text-muted focus:outline-2 focus:outline-primary sm:w-64"
        />
      </div>

      <!-- Mobile: cards -->
      <ul class="divide-y divide-border border-t border-border md:hidden">
        <li class="flex items-center justify-between gap-3 px-4 py-3">
          <div class="min-w-0">
            <p class="truncate font-medium">frigate</p>
            <p class="text-xs text-muted">PID 1342 · root</p>
          </div>
          <div class="shrink-0 text-right text-sm tabular-nums">
            <p>18.2% CPU</p>
            <p class="text-xs text-muted">412 MB</p>
          </div>
        </li>
        <li class="flex items-center justify-between gap-3 px-4 py-3">
          <div class="min-w-0">
            <p class="truncate font-medium">dockerd</p>
            <p class="text-xs text-muted">PID 812 · root</p>
          </div>
          <div class="shrink-0 text-right text-sm tabular-nums">
            <p>2.1% CPU</p>
            <p class="text-xs text-muted">96 MB</p>
          </div>
        </li>
      </ul>

      <!-- Desktop: table -->
      <div class="hidden overflow-x-auto md:block">
        <table class="w-full text-sm">
          <thead
            class="border-y border-border bg-background text-left text-xs uppercase tracking-wide text-muted"
          >
            <tr>
              <th class="px-5 py-2.5 font-medium">PID</th>
              <th class="px-5 py-2.5 font-medium">Name</th>
              <th class="px-5 py-2.5 font-medium">User</th>
              <th class="px-5 py-2.5 text-right font-medium">CPU</th>
              <th class="px-5 py-2.5 text-right font-medium">Memory</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr class="hover:bg-background">
              <td class="px-5 py-2.5 font-mono text-xs text-muted">1342</td>
              <td class="px-5 py-2.5 font-medium">frigate</td>
              <td class="px-5 py-2.5 text-muted">root</td>
              <td class="px-5 py-2.5 text-right tabular-nums">18.2%</td>
              <td class="px-5 py-2.5 text-right tabular-nums">412 MB</td>
            </tr>
            <tr class="hover:bg-background">
              <td class="px-5 py-2.5 font-mono text-xs text-muted">812</td>
              <td class="px-5 py-2.5 font-medium">dockerd</td>
              <td class="px-5 py-2.5 text-muted">root</td>
              <td class="px-5 py-2.5 text-right tabular-nums">2.1%</td>
              <td class="px-5 py-2.5 text-right tabular-nums">96 MB</td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
