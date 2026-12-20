import { createApp } from 'vue';
import App from './App.vue';
import ui from '@nuxt/ui/vue-plugin'
import { createRouter, createWebHistory } from 'vue-router'

//CSS 
import './assets/style/main.css'
import Stats from '@/views/Stats.vue';

const router = createRouter({
  routes: [
    {
        
            path: '/', redirect: '/stats'
    },
    {
        path: '/stats',
        name: 'Stats',
        component: Stats,

    }
  ],
  history: createWebHistory()
})

createApp(App).use(router).use(ui).mount('#app');
