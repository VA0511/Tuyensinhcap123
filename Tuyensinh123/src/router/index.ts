import { createRouter, createWebHistory } from 'vue-router'
import Login from '@/pages/Login/Login.vue'
import DashboardHocsinh from '@/pages/Student/Dashboard/DashboardHocsinh.vue'
import AdmissionForm from '@/pages/Student/AdmissionForm/AdmissionForm.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'login',
      component: Login
    },
    {
      path: '/student/dashboard',
      name: 'student-dashboard',
      component: DashboardHocsinh
    },
    {
      path: '/student/admission',
      name: 'student-admission',
      component: AdmissionForm
    }
  ]
})

export default router
