import { createApp } from 'vue';
import { createRouter, createWebHistory } from 'vue-router';

// Componenets
import App from './App.vue';
import Stats from '@/views/Stats.vue';

//CSS
import './assets/style/main.css';

const router = createRouter({
  routes: [
    {
      path: '/',
      redirect: '/stats',
    },
    {
      path: '/stats',
      name: 'Stats',
      component: Stats,
    },
    {
      path: '/sensors',
      name: 'Sensors',
      component: () => import('@/views/Sensors.vue'),
    },
  ],
  history: createWebHistory(),
});

createApp(App).use(router).mount('#app');
