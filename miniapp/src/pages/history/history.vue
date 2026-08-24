<template>
  <view class="container">
    <view class="header">
      <text class="page-title">如厕健康流水日记</text>
      <text class="page-sub">记录每一次身体代谢 · 支持点击修正</text>
    </view>

    <!-- 过滤器 -->
    <view class="filter-row">
      <view class="filter-chip" :class="{ active: filterType === 'all' }" @click="setFilter('all')">全部</view>
      <view class="filter-chip" :class="{ active: filterType === 'pee' }" @click="setFilter('pee')">💧 小便</view>
      <view class="filter-chip" :class="{ active: filterType === 'poop' }" @click="setFilter('poop')">💩 大便</view>
    </view>

    <!-- 瀑布流时间轴列表 -->
    <view class="timeline">
      <view class="timeline-item" v-for="item in records" :key="item.id" @click="openEditModal(item)">
        <view class="time-node" :class="item.toilet_type === 'poop' ? 'node-poop' : 'node-pee'"></view>
        <view class="item-card">
          <view class="item-top">
            <text class="item-type-tag" :class="item.toilet_type === 'poop' ? 'tag-poop' : 'tag-pee'">
              {{ item.toilet_type === 'poop' ? '💩 大便' : '💧 小便' }}
            </text>
            <text class="item-duration">{{ formatDuration(item.duration_seconds) }}</text>
          </view>

          <view class="item-time">
            <text>{{ formatDateTime(item.start_time) }}</text>
          </view>

          <view class="item-bottom" v-if="item.is_manual_corrected || item.user_remark">
            <text class="corrected-tag" v-if="item.is_manual_corrected">已人工修正</text>
            <text class="remark-content" v-if="item.user_remark">{{ item.user_remark }}</text>
          </view>
        </view>
      </view>

      <view class="empty-box" v-if="records.length === 0">
        <text class="empty-text">暂无历史记录</text>
      </view>
    </view>

    <!-- 手动修正与备注弹窗 -->
    <view class="modal-mask" v-if="showModal">
      <view class="modal-box">
        <text class="modal-title">修正如厕记录 #{{ currentItem?.id }}</text>
        
        <text class="form-label">类型选择</text>
        <view class="modal-type-grid">
          <view class="type-btn" :class="{ selected: editType === 'pee' }" @click="editType = 'pee'">💧 小便 (排尿)</view>
          <view class="type-btn" :class="{ selected: editType === 'poop' }" @click="editType = 'poop'">💩 大便 (排便)</view>
        </view>

        <text class="form-label">健康备注 / 标签</text>
        <input class="modal-input" v-model="editRemark" placeholder="如: 晨起顺畅、多喝水、轻微腹泻" />

        <view class="modal-actions">
          <button class="btn-cancel" @click="showModal = false">取消</button>
          <button class="btn-confirm" @click="saveEdit">保存修正</button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { api } from '../../api';

const records = ref<any[]>([]);
const filterType = ref('all');
const showModal = ref(false);
const currentItem = ref<any>(null);
const editType = ref('pee');
const editRemark = ref('');

const fetchList = async () => {
  try {
    const res = await api.getRecords({ page: 1, page_size: 50, toilet_type: filterType.value });
    records.value = res.list || [];
  } catch (e) {
    console.error(e);
  }
};

const setFilter = (type: string) => {
  filterType.value = type;
  fetchList();
};

const openEditModal = (item: any) => {
  currentItem.value = item;
  editType.value = item.toilet_type;
  editRemark.value = item.user_remark || '';
  showModal.value = true;
};

const saveEdit = async () => {
  if (!currentItem.value) return;
  await api.updateRecord(currentItem.value.id, editType.value, editRemark.value);
  showModal.value = false;
  uni.showToast({ title: '修改成功', icon: 'success' });
  fetchList();
};

const formatDuration = (secs: number) => {
  if (!secs) return '0秒';
  if (secs < 60) return `${secs}秒`;
  const m = Math.floor(secs / 60);
  const s = secs % 60;
  return `${m}分${s}秒`;
};

const formatDateTime = (iso: string) => {
  if (!iso) return '';
  const d = new Date(iso);
  return `${d.getMonth() + 1}月${d.getDate()}日 ${d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}`;
};

onMounted(() => {
  fetchList();
});
</script>

<style scoped>
.container {
  padding: 30rpx;
  background-color: #020617;
  min-height: 100vh;
}

.header {
  margin-bottom: 24rpx;
}

.page-title {
  font-size: 36rpx;
  font-weight: bold;
  color: #f8fafc;
  display: block;
}

.page-sub {
  font-size: 22rpx;
  color: #64748b;
  margin-top: 6rpx;
  display: block;
}

.filter-row {
  display: flex;
  gap: 16rpx;
  margin-bottom: 30rpx;
}

.filter-chip {
  padding: 10rpx 28rpx;
  border-radius: 30rpx;
  font-size: 24rpx;
  background: rgba(30, 41, 59, 0.6);
  color: #94a3b8;
  border: 1px solid rgba(71, 85, 105, 0.4);
}

.filter-chip.active {
  background: #10b981;
  color: #ffffff;
  border-color: #10b981;
}

.timeline {
  position: relative;
  padding-left: 20rpx;
}

.timeline-item {
  position: relative;
  margin-bottom: 24rpx;
}

.time-node {
  position: absolute;
  left: -20rpx;
  top: 24rpx;
  width: 16rpx;
  height: 16rpx;
  border-radius: 8rpx;
}

.node-pee { background: #38bdf8; }
.node-poop { background: #f97316; }

.item-card {
  background: rgba(15, 23, 42, 0.8);
  border-radius: 20rpx;
  padding: 24rpx;
  border: 1px solid rgba(51, 65, 85, 0.6);
}

.item-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.item-type-tag {
  font-size: 24rpx;
  font-weight: bold;
  padding: 4rpx 14rpx;
  border-radius: 8rpx;
}

.tag-pee { background: rgba(56, 189, 248, 0.15); color: #38bdf8; }
.tag-poop { background: rgba(249, 115, 22, 0.15); color: #f97316; }

.item-duration {
  font-size: 26rpx;
  font-weight: bold;
  color: #f1f5f9;
}

.item-time {
  font-size: 22rpx;
  color: #94a3b8;
  margin-top: 10rpx;
}

.item-bottom {
  display: flex;
  align-items: center;
  gap: 12rpx;
  margin-top: 12rpx;
  padding-top: 12rpx;
  border-top: 1px solid rgba(51, 65, 85, 0.4);
}

.corrected-tag {
  font-size: 20rpx;
  color: #f59e0b;
  background: rgba(245, 158, 11, 0.1);
  padding: 2rpx 8rpx;
  border-radius: 4rpx;
}

.remark-content {
  font-size: 22rpx;
  color: #10b981;
}

.modal-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.7);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40rpx;
}

.modal-box {
  width: 100%;
  background: #0f172a;
  border-radius: 28rpx;
  padding: 36rpx;
  border: 1px solid #334155;
}

.modal-title {
  font-size: 32rpx;
  font-weight: bold;
  color: #f8fafc;
  display: block;
  margin-bottom: 24rpx;
}

.form-label {
  font-size: 24rpx;
  color: #94a3b8;
  display: block;
  margin-top: 16rpx;
  margin-bottom: 10rpx;
}

.modal-type-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16rpx;
}

.type-btn {
  text-align: center;
  padding: 18rpx 0;
  border-radius: 16rpx;
  background: #1e293b;
  color: #94a3b8;
  font-size: 24rpx;
}

.type-btn.selected {
  background: rgba(16, 185, 129, 0.2);
  color: #10b981;
  border: 1px solid #10b981;
  font-weight: bold;
}

.modal-input {
  background: #1e293b;
  border: 1px solid #334155;
  border-radius: 16rpx;
  padding: 16rpx;
  color: #ffffff;
  font-size: 24rpx;
}

.modal-actions {
  display: flex;
  gap: 20rpx;
  margin-top: 36rpx;
}

.btn-cancel, .btn-confirm {
  flex: 1;
  font-size: 26rpx;
  padding: 16rpx 0;
  border-radius: 16rpx;
}

.btn-cancel { background: #1e293b; color: #94a3b8; }
.btn-confirm { background: #10b981; color: #ffffff; font-weight: bold; }
</style>
