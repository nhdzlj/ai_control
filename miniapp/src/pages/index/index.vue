<template>
  <view class="container">
    <!-- 顶部状态栏 -->
    <view class="header-card">
      <view class="header-top">
        <text class="title">主卧卫生间 · 马桶状态</text>
        <view class="badge" :class="realtime.power_source === 'usb' ? 'badge-usb' : 'badge-bat'">
          <text>{{ realtime.power_source === 'usb' ? '⚡ USB插电供电' : '🔋 电池 ' + realtime.battery_level + '%' }}</text>
        </view>
      </view>

      <!-- 动态呼吸光圈 -->
      <view class="radar-box">
        <view class="radar-circle" :class="realtime.is_occupied ? 'occupied-circle' : 'vacant-circle'">
          <text class="radar-icon">{{ realtime.is_occupied ? '⏳' : '✓' }}</text>
        </view>
        <view class="radar-text">
          <text class="state-title" :style="{ color: realtime.is_occupied ? '#f97316' : '#10b981' }">
            {{ realtime.is_occupied ? '有人使用中' : '空闲中' }}
          </text>
          <text class="state-sub">
            {{ realtime.is_occupied ? '已占用 ' + formatDuration(liveSeconds) : '马桶当前无人占用' }}
          </text>
        </view>
      </view>

      <view class="header-footer">
        <text class="device-tag">设备ID: {{ realtime.device_id || 'toilet_sensor_01' }}</text>
        <text class="signal-tag">信号: 良好</text>
      </view>
    </view>

    <!-- 今日概览 -->
    <view class="section-title">今日如厕概览</view>
    <view class="stats-grid">
      <view class="stat-card pee-card">
        <text class="stat-label">💧 小便次数</text>
        <view class="stat-val-row">
          <text class="stat-val text-sky">{{ realtime.today_pee_count }}</text>
          <text class="stat-unit">次</text>
        </view>
        <text class="stat-tip">平均耗时 ~42秒</text>
      </view>

      <view class="stat-card poop-card">
        <text class="stat-label">💩 大便次数</text>
        <view class="stat-val-row">
          <text class="stat-val text-orange">{{ realtime.today_poop_count }}</text>
          <text class="stat-unit">次</text>
        </view>
        <text class="stat-tip">平均耗时 ~6.2分钟</text>
      </view>
    </view>

    <!-- 最近一次如厕 -->
    <view class="section-title">最近一次记录</view>
    <view class="last-record-card" v-if="realtime.last_record">
      <view class="last-top">
        <text class="tag" :class="realtime.last_record.toilet_type === 'poop' ? 'tag-poop' : 'tag-pee'">
          {{ realtime.last_record.toilet_type === 'poop' ? '💩 大便' : '💧 小便' }}
        </text>
        <text class="duration-text">耗时 {{ formatDuration(realtime.last_record.duration_seconds) }}</text>
      </view>
      <text class="time-detail">时间: {{ formatTime(realtime.last_record.start_time) }} ~ {{ formatTime(realtime.last_record.end_time) }}</text>
      <text class="remark-text" v-if="realtime.last_record.user_remark">备注: {{ realtime.last_record.user_remark }}</text>
    </view>
    <view class="empty-card" v-else>
      <text class="empty-text">今日暂无如厕记录</text>
    </view>

    <!-- 快捷模拟测试按钮 (便于随时体验) -->
    <view class="section-title">硬件模拟器 (一键测试体验)</view>
    <view class="sim-grid">
      <button class="sim-btn sim-pee" @click="handleSimulate('pee')">模拟小便 (45s)</button>
      <button class="sim-btn sim-poop" @click="handleSimulate('poop')">模拟大便 (6min)</button>
      <button class="sim-btn sim-enter" @click="handleSimulate('enter')">模拟坐下占用</button>
      <button class="sim-btn sim-leave" @click="handleSimulate('leave')">模拟起身离开</button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue';
import { api, ToiletRealtimeStatus } from '../../api';

const realtime = ref<ToiletRealtimeStatus>({
  device_id: 'toilet_sensor_01',
  is_occupied: false,
  occupied_since: '',
  current_duration: 0,
  battery_level: 100,
  power_source: 'usb',
  rssi: -55,
  is_online: true,
  today_pee_count: 0,
  today_poop_count: 0,
  last_record: null
});

const liveSeconds = ref(0);
let timer: any = null;

const fetchRealtime = async () => {
  try {
    const res = await api.getRealtimeStatus();
    if (res) realtime.value = res;
  } catch (e) {
    console.error(e);
  }
};

const handleSimulate = async (type: string) => {
  if (type === 'pee') await api.simulateEvent({ duration_seconds: 45 });
  if (type === 'poop') await api.simulateEvent({ duration_seconds: 370 });
  if (type === 'enter') await api.simulateEvent({ presence: true });
  if (type === 'leave') await api.simulateEvent({ presence: false });
  uni.showToast({ title: '已模拟触发', icon: 'none' });
  fetchRealtime();
};

const formatDuration = (secs: number) => {
  if (!secs) return '0秒';
  if (secs < 60) return `${secs}秒`;
  const m = Math.floor(secs / 60);
  const s = secs % 60;
  return `${m}分${s}秒`;
};

const formatTime = (iso: string) => {
  if (!iso) return '';
  const d = new Date(iso);
  return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
};

onMounted(() => {
  fetchRealtime();
  timer = setInterval(() => {
    if (realtime.value.is_occupied && realtime.value.occupied_since) {
      const start = new Date(realtime.value.occupied_since).getTime();
      liveSeconds.value = Math.max(0, Math.floor((Date.now() - start) / 1000));
    } else {
      liveSeconds.value = 0;
    }
  }, 1000);
});

onUnmounted(() => {
  if (timer) clearInterval(timer);
});
</script>

<style scoped>
.container {
  padding: 30rpx;
  background-color: #020617;
  min-height: 100vh;
}

.header-card {
  background: linear-gradient(135deg, rgba(30, 41, 59, 0.9), rgba(15, 23, 42, 0.95));
  border: 1px solid rgba(71, 85, 105, 0.4);
  border-radius: 28rpx;
  padding: 36rpx;
  box-shadow: 0 16rpx 32rpx rgba(0, 0, 0, 0.4);
}

.header-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.title {
  font-size: 28rpx;
  font-weight: bold;
  color: #94a3b8;
}

.badge {
  padding: 6rpx 18rpx;
  border-radius: 20rpx;
  font-size: 22rpx;
}

.badge-usb {
  background: rgba(16, 185, 129, 0.15);
  color: #10b981;
  border: 1px solid rgba(16, 185, 129, 0.3);
}

.badge-bat {
  background: rgba(56, 189, 248, 0.15);
  color: #38bdf8;
  border: 1px solid rgba(56, 189, 248, 0.3);
}

.radar-box {
  display: flex;
  align-items: center;
  margin: 36rpx 0;
  gap: 30rpx;
}

.radar-circle {
  width: 130rpx;
  height: 130rpx;
  border-radius: 65rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.vacant-circle {
  background: rgba(16, 185, 129, 0.15);
  border: 4rpx solid #10b981;
}

.occupied-circle {
  background: #f97316;
}

.radar-icon {
  font-size: 48rpx;
  color: #ffffff;
}

.state-title {
  font-size: 40rpx;
  font-weight: 800;
  display: block;
}

.state-sub {
  font-size: 24rpx;
  color: #94a3b8;
  margin-top: 6rpx;
  display: block;
}

.header-footer {
  display: flex;
  justify-content: space-between;
  border-top: 1px solid rgba(71, 85, 105, 0.3);
  padding-top: 20rpx;
  font-size: 22rpx;
  color: #64748b;
}

.section-title {
  font-size: 30rpx;
  font-weight: bold;
  color: #f1f5f9;
  margin: 40rpx 0 20rpx 0;
}

.stats-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20rpx;
}

.stat-card {
  background: rgba(15, 23, 42, 0.8);
  border-radius: 24rpx;
  padding: 28rpx;
  border: 1px solid rgba(51, 65, 85, 0.6);
}

.pee-card { border-left: 6rpx solid #38bdf8; }
.poop-card { border-left: 6rpx solid #f97316; }

.stat-label {
  font-size: 24rpx;
  color: #94a3b8;
}

.stat-val-row {
  display: flex;
  align-items: baseline;
  margin: 12rpx 0 6rpx 0;
  gap: 8rpx;
}

.stat-val {
  font-size: 48rpx;
  font-weight: 900;
}

.text-sky { color: #38bdf8; }
.text-orange { color: #f97316; }

.stat-unit {
  font-size: 22rpx;
  color: #64748b;
}

.stat-tip {
  font-size: 20rpx;
  color: #64748b;
}

.last-record-card {
  background: rgba(15, 23, 42, 0.8);
  border-radius: 24rpx;
  padding: 28rpx;
  border: 1px solid rgba(51, 65, 85, 0.6);
}

.last-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.tag {
  font-size: 24rpx;
  font-weight: bold;
  padding: 6rpx 16rpx;
  border-radius: 12rpx;
}

.tag-poop {
  background: rgba(249, 115, 22, 0.2);
  color: #f97316;
}

.tag-pee {
  background: rgba(56, 189, 248, 0.2);
  color: #38bdf8;
}

.duration-text {
  font-size: 26rpx;
  font-weight: bold;
  color: #e2e8f0;
}

.time-detail {
  display: block;
  font-size: 22rpx;
  color: #94a3b8;
  margin-top: 12rpx;
}

.remark-text {
  display: block;
  font-size: 22rpx;
  color: #10b981;
  margin-top: 8rpx;
}

.empty-card {
  padding: 40rpx;
  text-align: center;
  background: rgba(15, 23, 42, 0.5);
  border-radius: 24rpx;
}

.empty-text {
  font-size: 24rpx;
  color: #64748b;
}

.sim-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16rpx;
}

.sim-btn {
  font-size: 24rpx;
  border-radius: 20rpx;
  padding: 18rpx 0;
  font-weight: bold;
  border: none;
}

.sim-pee { background: rgba(56, 189, 248, 0.2); color: #38bdf8; }
.sim-poop { background: rgba(249, 115, 22, 0.2); color: #f97316; }
.sim-enter { background: rgba(16, 185, 129, 0.2); color: #10b981; }
.sim-leave { background: rgba(239, 68, 68, 0.2); color: #ef4444; }
</style>
