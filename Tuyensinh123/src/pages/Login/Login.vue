<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';

const email = ref('')
const password = ref('')
const router = useRouter();

const handleLogin = () => {
  if (email.value === 'hocsinh@123.com' && password.value === '123456') {
    // Đăng nhập thành công, chuyển hướng đến trang dashboard của học sinh
    router.push('/student/dashboard');
  } else {
    // Xử lý đăng nhập thất bại
    alert('Email hoặc mật khẩu không đúng!');
  }
}
</script>

<template>
  <div class="login-page-container">
    <div class="page-brand">
      <svg width="36" height="36" viewBox="0 0 24 24" fill="none" stroke="#667eea" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" class="logo">
        <path d="M4.26 10.147a60.436 60.436 0 00-.491 6.347A48.627 48.627 0 0112 20.904a48.627 48.627 0 018.232-4.41 60.46 60.46 0 00-.491-6.347m-15.482 0a50.57 50.57 0 00-2.658-.813A59.905 59.905 0 0112 3.493a59.905 59.905 0 0110.399 5.84c-.896.248-1.783.52-2.658.814m-15.482 0l.07.07a60.43 60.43 0 002.488 5.571m11.354 0l.07.07a60.43 60.43 0 012.488 5.571m0 0l-11.424 0" />
      </svg>
      <span>Tuyensinh123</span>
    </div>
    <div class="login-main-content">
      <div class="feature-introduction">
        <h2>Hệ thống tuyển sinh trực tuyến</h2>
        <p>Giải pháp toàn diện, hiện đại và đáng tin cậy cho công tác tuyển sinh các cấp học.</p>
        <ul>
          <li><span class="feature-icon">✔</span> Tra cứu thông tin tuyển sinh nhanh chóng, chính xác.</li>
          <li><span class="feature-icon">✔</span> Nộp hồ sơ trực tuyến tiện lợi, mọi lúc mọi nơi.</li>
          <li><span class="feature-icon">✔</span> Theo dõi trạng thái hồ sơ và nhận kết quả online.</li>
        </ul>
      </div>
      <div class="login-form-wrapper">
          <h2>Đăng nhập</h2>
          <form @submit.prevent="handleLogin">
            <div class="form-field">
              <label for="email">Email</label>
              <input id="email" type="email" v-model="email" required placeholder="Nhập email của bạn" />
            </div>
            <div class="form-field">
              <label for="password">Mật khẩu</label>
              <input id="password" type="password" v-model="password" required placeholder="Nhập mật khẩu của bạn" />
            </div>
            <button type="submit" class="submit-button">Đăng nhập</button>
          </form>
        </div>
    </div>
  </div>
</template>

<style>
  /* Import file CSS để có cấu trúc hệ thống mạch lạc hơn */
  @import '@/pages/Login/Login.css';
</style>