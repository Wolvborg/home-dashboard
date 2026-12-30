import { ref, watchEffect } from 'vue';

const theme = ref(localStorage.getItem('theme') ?? 'system');
const media = matchMedia('(prefers-color-scheme: dark)');

function apply() {
  const dark = theme.value === 'dark' || (theme.value === 'system' && media.matches);
  document.documentElement.classList.toggle('dark', dark);
}

media.addEventListener('change', apply); // follow OS changes live
watchEffect(() => {
  localStorage.setItem('theme', theme.value);
  apply();
});

export const useTheme = () => ({ theme });
