<template>
  <PageLayout :title="String($route.meta.title ?? 'Thông báo nhập học')" :subtitle="String($route.meta.description ?? 'Quản lý thông báo nhập học.')">
    <Card variant="elevated" padding="none" class="school-tab">
      <div class="school-tab__toolbar"><div class="school-tab__search"><MagnifyingGlassIcon class="icon" /><input v-model="search" type="search" placeholder="Tìm thông báo" /></div><Button variant="primary" icon="DocumentPlusIcon" @click="openCreate">Tạo thông báo</Button></div>
      <div class="school-tab__stats"><div><span>Thông báo</span><strong>{{ records.length }}</strong></div><div><span>Đang hiển thị</span><strong>{{ publishedCount }}</strong></div><div><span>Đã lưu nháp</span><strong>{{ records.length-publishedCount }}</strong></div></div>
      <div class="school-tab__table-wrap"><table class="school-tab__table"><thead><tr><th>Mã thông báo</th><th>Tiêu đề</th><th>Đối tượng</th><th>Ngày đăng</th><th>Trạng thái</th><th>Thao tác</th></tr></thead>
        <tbody><tr v-for="item in filtered" :key="item.id"><td>{{ item.id }}</td><td>{{ item.title }}</td><td>{{ item.target_type === 'all' ? 'Toàn hệ thống' : 'Học sinh trường' }}</td><td>{{ formatDate(item.published_at ?? item.created_at) }}</td><td><Badge :variant="item.published_at ? 'success' : 'warning'" :dot="true">{{ item.published_at ? 'Đang hiển thị' : 'Đã lưu nháp' }}</Badge></td><td><div class="actions"><Button variant="ghost" size="sm" icon="EditIcon" @click="openEdit(item)" /><Button variant="ghost" size="sm" icon="TrashIcon" @click="remove(item)" /></div></td></tr></tbody>
      </table></div>
    </Card>
    <Teleport to="body"><div v-if="showModal" class="school-modal__overlay" @click.self="closeModal"><section class="school-modal"><div class="school-modal__header"><h2>{{ editing ? 'Chỉnh sửa thông báo' : 'Tạo thông báo mới' }}</h2><button class="school-modal__close" @click="closeModal">×</button></div><div class="school-modal__body"><label class="school-modal__field">Tiêu đề<input v-model="form.title" /></label><label class="school-modal__field">Nội dung<textarea v-model="form.body" rows="4" /></label><div class="school-modal__field"><span>Đối tượng</span><p class="school-announcements__scope">Học sinh của trường đang quản lý</p></div><label class="school-modal__field">Thời gian hiển thị từ<input v-model="form.published_at" type="datetime-local" /></label><label class="school-modal__field">Hết hạn lúc<input v-model="form.expires_at" type="datetime-local" /></label></div><div class="school-modal__footer"><Button variant="secondary" @click="closeModal">Hủy</Button><Button :loading="saving" @click="save">{{ editing ? 'Cập nhật' : 'Tạo' }}</Button></div></section></div></Teleport>
  </PageLayout>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import { MagnifyingGlassIcon } from '@/components/ui/icons'
import { schoolAdminApi, type SchoolAnnouncement } from '@/services/api'
import { useToast } from '@/composables/useToast'
const toast=useToast(),records=ref<SchoolAnnouncement[]>([]),search=ref(''),showModal=ref(false),editing=ref<SchoolAnnouncement|null>(null),saving=ref(false)
const form=ref({title:'',body:'',published_at:'',expires_at:''})
const filtered=computed(()=>{const q=search.value.trim().toLowerCase();return !q?records.value:records.value.filter(item=>item.title.toLowerCase().includes(q)||item.body.toLowerCase().includes(q))})
const publishedCount=computed(()=>records.value.filter(item=>item.published_at).length)
const formatDate=(value?:string|null)=>value?new Date(value).toLocaleDateString('vi-VN'):'—'
const toLocalDateTimeInput=(value?:string|null)=>{if(!value)return '';const date=new Date(value);date.setMinutes(date.getMinutes()-date.getTimezoneOffset());return date.toISOString().slice(0,16)}
const toRfc3339=(value:string)=>value?new Date(value).toISOString():undefined
const getError=(error:unknown)=>(error as {response?:{data?:{message?:string}}}).response?.data?.message??'Vui lòng thử lại sau.'
const load=async()=>{try{records.value=await schoolAdminApi.listAnnouncements()}catch(error){toast.error('Không thể tải thông báo',getError(error))}}
onMounted(load)
const openCreate=()=>{editing.value=null;form.value={title:'',body:'',published_at:'',expires_at:''};showModal.value=true}
const openEdit=(item:SchoolAnnouncement)=>{editing.value=item;form.value={title:item.title,body:item.body,published_at:toLocalDateTimeInput(item.published_at),expires_at:toLocalDateTimeInput(item.expires_at)};showModal.value=true}
const closeModal=()=>{showModal.value=false;editing.value=null}
const save=async()=>{if(!form.value.title.trim()||!form.value.body.trim()){toast.error('Thiếu thông tin','Vui lòng nhập tiêu đề và nội dung.') ;return}saving.value=true;try{const publishedAt=toRfc3339(form.value.published_at),expiresAt=toRfc3339(form.value.expires_at);if(editing.value)await schoolAdminApi.updateAnnouncement(editing.value.id,{title:form.value.title.trim(),body:form.value.body.trim(),published_at:publishedAt,expires_at:expiresAt});else await schoolAdminApi.createAnnouncement({title:form.value.title.trim(),body:form.value.body.trim(),published_at:publishedAt||new Date().toISOString(),expires_at:expiresAt});toast.success(editing.value?'Đã cập nhật thông báo':'Đã tạo thông báo');closeModal();await load()}catch(error){toast.error('Không thể lưu thông báo',getError(error))}finally{saving.value=false}}
const remove=async(item:SchoolAnnouncement)=>{if(!confirm(`Xóa thông báo "${item.title}"?`))return;try{await schoolAdminApi.deleteAnnouncement(item.id);toast.success('Đã xóa thông báo');await load()}catch(error){toast.error('Không thể xóa thông báo',getError(error))}}
</script>
<style scoped src="./Announcements.css"></style>
<style scoped>
.school-announcements__scope {
  margin: 0;
  color: var(--color-text-secondary);
}
</style>
