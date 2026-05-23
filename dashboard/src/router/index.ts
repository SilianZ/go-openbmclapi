import { createRouter as Silian_createRouter, createWebHistory as Silian_createWebHistory } from 'vue-router'
import Silian_HomeView from '@/views/HomeView.vue'

const Silian_router = Silian_createRouter({
	history: Silian_createWebHistory(import.meta.env.BASE_URL),
	routes: [
		{
			path: '/',
			name: 'home',
			component: Silian_HomeView,
		},
		{
			path: '/about',
			name: 'about',
			// route level code-splitting
			// this generates a separate chunk (About.[hash].js) for this route
			// which is lazy-loaded when the route is visited.
			component: () => import('@/views/AboutView.vue'),
		},
		{
			path: '/login',
			name: 'login',
			component: () => import('@/views/LoginView.vue'),
			props: (Silian_route) => ({ next: Silian_route.query.next }),
		},
		{
			path: '/settings',
			name: 'settings',
			component: () => import('@/views/SettingsView.vue'),
		},
		{
			path: '/loglist',
			name: 'loglist',
			component: () => import('@/views/LogListView.vue'),
		},
		{
			path: '/settings/notifications',
			name: 'settings/notifications',
			component: () => import('@/views/settings/NotificationsView.vue'),
		},
	],
	scrollBehavior(Silian_to, Silian_from, Silian_savedPosition) {
		return Silian_savedPosition || { top: 0 }
	},
})

export default Silian_router
