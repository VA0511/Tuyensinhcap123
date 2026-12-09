<template>
  <PageLayout :title="String($route.meta.title ?? 'Báo cáo trường')" :subtitle="String($route.meta.description ?? 'Báo cáo tuyển sinh của trường.')">
    <Card variant="elevated" padding="none" class="school-tab">
      <div class="school-tab__toolbar"><div class="school-tab__search"><MagnifyingGlassIcon class="icon" /><input v-model="search" type="search" placeholder="Tìm báo cáo" /></div><Button variant="primary" icon="DocumentPlusIcon" @click="exportCsv">Xuất báo cáo</Button></div>
      <div class="school-tab__stats"><div><span>Báo cáo</span><strong>{{ records.length }}</strong></div><div><span>Đã xuất</span><strong>{{ completedCount }}</strong></div><div><span>Đang xử lý</span><strong>{{ records.length-completedCount }}</strong></div></div>
      <div class="school-tab__table-wrap"><table class="school-tab__table"><thead><tr><th>Mã báo cáo</th><th>Tên báo cáo</th><th>Kỳ dữ liệu</th><th>Người tạo</th><th>Trạng thái</th><th>Thao tác</th></tr></thead>
        <tbody><tr v-for="item in filtered" :key="item.id"><td>{{ item.id }}</td><td>{{ item.report_name }}</td><td>{{ item.period || '—' }}</td><td>{{ item.requested_by || 'Admin trường' }}</td><td><Badge :variant="item.status === 'completed' ? 'success' : 'warning'" :dot="true">{{ item.status === 'completed' ? 'Đã xuất' : 'Đang xử lý' }}</Badge></td><td><Button variant="ghost" size="sm" icon="EyeIcon" @click="viewing=item">Chi tiết</Button></td></tr></tbody>
      </table></div>
    </Card>
    <Teleport to="body"><div v-if="viewing" class="school-modal__overlay" @click.self="viewing=null"><section class="school-modal"><div class="school-modal__header"><h2>Chi tiết báo cáo</h2><button class="school-modal__close" @click="viewing=null">×</button></div><dl class="school-modal__body school-modal__grid"><div><dt>Mã báo cáo</dt><dd>{{ viewing.id }}</dd></div><div><dt>Tên báo cáo</dt><dd>{{ viewing.report_name }}</dd></div><div><dt>Kỳ dữ liệu</dt><dd>{{ viewing.period || '—' }}</dd></div><div><dt>Ngày tạo</dt><dd>{{ formatDate(viewing.created_at) }}</dd></div></dl><div class="school-modal__footer"><Button variant="secondary" @click="viewing=null">Đóng</Button></div></section></div></Teleport>
  </PageLayout>
</template>
<script setup lang="ts">
import { computed,onMounted,ref } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import { MagnifyingGlassIcon } from '@/components/ui/icons'
import type { SchoolReport } from '@/services/api'
import { useSchoolStaff } from '@/composables/useSchoolStaff'
import { useToast } from '@/composables/useToast'
const { api }=useSchoolStaff(),toast=useToast(),records=ref<SchoolReport[]>([]),search=ref(''),viewing=ref<SchoolReport|null>(null)
const filtered=computed(()=>{const q=search.value.trim().toLowerCase();return !q?records.value:records.value.filter(item=>`${item.id} ${item.report_name} ${item.period}`.toLowerCase().includes(q))})
const completedCount=computed(()=>records.value.filter(item=>item.status==='completed').length)
const formatDate=(value?:string|null)=>value?new Date(value).toLocaleDateString('vi-VN'):'—'
onMounted(async()=>{try{records.value=await api.value.listReports()}catch(error){toast.error('Không thể tải báo cáo','Vui lòng thử lại sau.')}})
const exportCsv=()=>{const header=['Mã báo cáo','Tên báo cáo','Kỳ dữ liệu','Người tạo','Trạng thái'];const rows=filtered.value.map(item=>[item.id,item.report_name,item.period||'—',item.requested_by||'Admin trường',item.status==='completed'?'Đã xuất':'Đang xử lý']);const csv=[header,...rows].map(row=>row.map(value=>`"${String(value).replaceAll('"','""')}"`).join(',')).join('\r\n');const url=URL.createObjectURL(new Blob(['\uFEFF'+csv],{type:'text/csv;charset=utf-8'}));const link=document.createElement('a');link.href=url;link.download='bao-cao-tuyen-sinh.csv';link.click();URL.revokeObjectURL(url)}
</script>
<style scoped src="./Reports.css"></style>
