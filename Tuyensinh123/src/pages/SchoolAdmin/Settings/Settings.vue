<template>
  <PageLayout :title="String($route.meta.title ?? 'Cài đặt trường')" :subtitle="String($route.meta.description ?? 'Cấu hình thông tin trường.')">
    <Card variant="elevated" padding="lg" class="school-settings">
      <div class="school-settings__header"><div><h2>Thông tin trường</h2><p>Cập nhật thông tin hiển thị trong tuyển sinh.</p></div><Button variant="secondary" icon="RefreshCwIcon" @click="restore">Khôi phục mặc định</Button></div>
      <div class="school-settings__grid"><label>Tên trường<input v-model="form.name" /></label><label>Mã trường<input v-model="form.code" /></label><label>Địa chỉ<input v-model="form.address" /></label><label>Email liên hệ<input v-model="form.email" type="email" /></label><label>Số điện thoại<input v-model="form.phone" /></label></div>
      <Button variant="primary" :loading="saving" @click="save">Lưu thay đổi</Button>
    </Card>
  </PageLayout>
</template>
<script setup lang="ts">
import { onMounted,ref } from 'vue'
import PageLayout from '@/components/layout/PageLayout.vue'
import Card from '@/components/ui/Card.vue'
import Button from '@/components/ui/Button.vue'
import { schoolAdminApi } from '@/services/api'
import { useToast } from '@/composables/useToast'
const toast=useToast(),saving=ref(false)
const form=ref({name:'',code:'',address:'',email:'',phone:''})
const getError=(error:unknown)=>(error as {response?:{data?:{message?:string}}}).response?.data?.message??'Vui lòng thử lại sau.'
const load=async()=>{try{const settings=await schoolAdminApi.getSettings();form.value={name:settings.name,code:settings.code,address:settings.address,email:settings.email,phone:settings.phone}}catch(error){toast.error('Không thể tải thông tin trường',getError(error))}}
onMounted(load)
const restore=load
const save=async()=>{if(!form.value.name.trim()||!form.value.code.trim()){toast.error('Thiếu thông tin','Tên trường và mã trường là bắt buộc.') ;return}saving.value=true;try{const updated=await schoolAdminApi.updateSettings(form.value);form.value={name:updated.name,code:updated.code,address:updated.address,email:updated.email,phone:updated.phone};toast.success('Đã lưu thay đổi thông tin trường')}catch(error){toast.error('Không thể lưu thông tin trường',getError(error))}finally{saving.value=false}}
</script>
<style scoped src="./Settings.css"></style>
