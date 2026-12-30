<script setup lang="ts">
import { ref } from 'vue';

const data = ref<{ status: string }>();
async function getStats() {
  try {
    const response = await fetch('/api/health');
    data.value = await response.json();
    console.log(data.value);
  } catch (error) {
    console.error(error);

    data.value = {
      status: 'Error',
    };
  }
}

getStats();
</script>
