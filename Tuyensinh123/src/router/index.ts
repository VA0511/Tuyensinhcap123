import { createRouter, createWebHistory } from 'vue-router'
import Login from '@/pages/Login/Login.vue'
import DashboardHocsinh from '@/pages/Student/Dashboard/DashboardHocsinh.vue'
import AdmissionForm from '@/pages/Student/AdmissionForm/AdmissionForm.vue'
import StudentInfo from '@/pages/Student/StudentInfo/StudentInfo.vue'
import Result from '@/pages/Student/Result/Result.vue'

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
    },
    {
      path: '/student/profile',
      name: 'student-profile',
      component: StudentInfo
    },
    {
      path: '/student/result',
      name: 'student-result',
      component: Result
    }
  ]
})

export default router
