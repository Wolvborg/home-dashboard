<script setup lang="ts">
import { ref } from 'vue';

const data = ref<{ status: string }>();

async function getStats() {
  try {
    const response = await fetch('/api/health');
    data.value = await response.json();
  } catch (error) {
    console.error(error);

    data.value = {
      status: 'Error',
    };
  }
}

getStats();
</script>

<template>
  <h1>You did it!</h1>
  <p>
    Visit <a href="https://vuejs.org/" target="_blank" rel="noopener">vuejs.org</a> to read the
    documentation
  </p>
  <p>{{ data?.status }}</p>
</template>

<style scoped></style>
