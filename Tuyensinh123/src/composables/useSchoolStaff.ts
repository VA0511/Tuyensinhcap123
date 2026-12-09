// School pages shared by the school administrator (/school-admin) and teachers
// (/teacher): the page's area picks the API and the links it navigates to.
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { schoolAdminApi, teacherApi, type SchoolStaffApi } from '@/services/api'

export function useSchoolStaff() {
  const route = useRoute()
  const isTeacher = computed(() => route.path === '/teacher' || route.path.startsWith('/teacher/'))
  const api = computed<SchoolStaffApi>(() => (isTeacher.value ? teacherApi : schoolAdminApi))
  const basePath = computed(() => (isTeacher.value ? '/teacher' : '/school-admin'))
  const roleLabel = computed(() => (isTeacher.value ? 'GIÁO VIÊN' : 'ADMIN TRƯỜNG'))
  return { isTeacher, api, basePath, roleLabel }
}
