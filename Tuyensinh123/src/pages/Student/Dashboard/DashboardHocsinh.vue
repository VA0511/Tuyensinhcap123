<template>
  <div class="dashboard-layout">
    <SidebarHocsinh />
    <div class="main-container">
      <header class="dashboard-header">
        <div class="header-brand">
          <div class="brand-text">
          </div>
        </div>
        <div class="header-actions">
          <div class="action-icon">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"></path><path d="M13.73 21a2 2 0 0 1-3.46 0"></path></svg>
          </div>
          <div class="user-profile">
            <img src="https://i.pravatar.cc/32" alt="User Avatar" class="avatar">
            <div class="user-info">
              <span class="user-name">Nguyễn Văn A</span>
            </div>
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="6 9 12 15 18 9"></polyline></svg>
          </div>
        </div>
      </header>
      <main class="dashboard-main">
        <div class="cards-grid">
          <div class="card-column-1">
            <div class="card">
              <h3 class="card-title">TỔNG QUAN HỒ SƠ</h3>
              <div class="profile-overview">
                <img src="https://i.pravatar.cc/64" alt="Student Avatar" class="student-avatar">
                <div class="student-info">
                  <p>Học sinh: <strong>Nguyễn Văn A</strong></p>
                  <p>Mã: <strong>HS12345</strong></p>
                </div>
              </div>
              <div class="status-timeline">
                <div class="status-item completed">
                  <div class="status-dot"></div>
                  <div class="status-line"></div>
                  <div class="status-label">Đã nộp</div>
                </div>
                <div class="status-item active">
                  <div class="status-dot"></div>
                  <div class="status-line"></div>
                  <div class="status-label">Đang xử lý</div>
                </div>
                <div class="status-item">
                  <div class="status-dot"></div>
                  <div class="status-label">Công bố kết quả</div>
                </div>
              </div>
            </div>
            <div class="card">
              <h3 class="card-title">HỒ SƠ CỦA TÔI</h3>
              <table class="records-table">
                <thead>
                  <tr>
                    <th>Mã Hồ sơ</th>
                    <th>Ngày Nộp</th>
                    <th>Tỉnh</th>
                    <th>Trường (Nguyện vọng 1)</th>
                    <th>Trạng thái</th>
                  </tr>
                </thead>
                <tbody>
                  <tr>
                    <td>HS12345</td>
                    <td>10/05/2024</td>
                    <td>Nghệ An</td>
                    <td>THPT Phan Bội Châu</td>
                    <td><span class="status-tag status-pending">Đang xử lý</span></td>
                  </tr>
                  <tr>
                    <td>HS67890</td>
                    <td>05/05/2024</td>
                    <td>Hà Tĩnh</td>
                    <td>THPT Chuyên Hà Tĩnh</td>
                    <td><span class="status-tag status-approved">Đã duyệt</span></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
          <div class="card-column-2">
            <div class="card">
              <h3 class="card-title">ĐĂNG KÝ TUYỂN SINH MỚI</h3>
              <div class="form-step">
                <div class="step-number">1</div>
                <div class="step-content">
                  <label for="city">Tỉnh/Thành phố</label>
                  <select id="city" class="form-select">
                    <option>Nghệ An</option>
                    <option>Hà Tĩnh</option>
                    <option>Hải Phòng</option>
                  </select>
                </div>
              </div>
               <div class="form-step">
                <div class="step-number">2</div>
                <div class="step-content">
                  <label for="school">Chọn Trường</label>
                  <select id="school" class="form-select">
                    <option>Chọn khu vực & Trường...</option>
                  </select>
                </div>
              </div>
              <button class="btn btn-primary btn-full-width">Tiếp tục</button>
            </div>
            <div class="card">
              <h3 class="card-title">TRA CỨU KẾT QUẢ</h3>
              <label for="record-id">Nhập Mã Hồ sơ (ví dụ: HS12345)...</label>
              <input type="text" id="record-id" class="form-input" placeholder="HS12345">
              <button class="btn btn-primary btn-full-width">Tra cứu</button>
              <div class="result-card">
                <div class="result-header">
                  <span>HS12345</span>
                  <span class="result-status">TRÚNG TUYỂN</span>
                </div>
                <div class="result-body">
                  <p>Học sinh: <strong>Nguyễn Văn A</strong></p>
                  <p>Trường trúng tuyển: <strong>THPT Phan Bội Châu</strong></p>
                  <button class="btn btn-secondary">XEM THÔNG BÁO NHẬP HỌC</button>
                </div>
                <div class="result-footer">
                  <strong>Nét xem thông báo nhập học:</strong>
                  <ul>
                    <li>Học sinh: Nguyễn Văn A</li>
                    <li>Trường trúng tuyển: THPT Phan Bội Châu</li>
                  </ul>
                </div>
              </div>
            </div>
          </div>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import SidebarHocsinh from '@/components/Sidebar/SidebarHocsinh.vue'
</script>

<style>
  @import './DashboardHocsinh.css';
</style>