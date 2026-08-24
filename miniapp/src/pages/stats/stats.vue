<template>
  <view class="container">
    <view class="header">
      <text class="page-title">健康分析与周报</text>
      <text class="page-sub">基于物联网传感器连续时序分析</text>
    </view>

    <!-- 肠道健康评分卡 -->
    <view class="score-card">
      <view class="score-left">
        <text class="score-label">肠道排便规律评分</text>
        <view class="score-num-row">
          <text class="score-num">92</text>
          <text class="score-unit">/ 100 优</text>
        </view>
        <text class="score-desc">晨间排便规律稳定，代谢良好</text>
      </view>
      <view class="score-badge">
        <text class="score-badge-text">规律</text>
      </view>
    </view>

    <!-- 统计指标网格 -->
    <view class="stats-grid">
      <view class="mini-stat">
        <text class="mini-label">7日总如厕</text>
        <text class="mini-val">{{ stats?.total_visits || 0 }} 次</text>
      </view>
      <view class="mini-stat">
        <text class="mini-label">小便均时</text>
        <text class="mini-val text-sky">{{ stats?.average_pee_seconds || 0 }} 秒</text>
      </view>
      <view class="mini-stat">
        <text class="mini-label">大便均时</text>
        <text class="mini-val text-orange">{{ stats ? (stats.average_poop_seconds / 60).toFixed(1) : 0 }} 分钟</text>
      </view>
      <view class="mini-stat">
        <text class="mini-label">久坐超时次数</text>
        <text class="mini-val text-emerald">0 次</text>
      </view>
    </view>

    <!-- 每日趋势列表 -->
    <view class="section-title">每日排便/排尿趋势</view>
    <view class="trend-list" v-if="stats?.daily_trends">
      <view class="trend-item" v-for="d in stats.daily_trends" :key="d.date">
        <text class="trend-date">{{ d.date.slice(5) }}</text>
        <view class="trend-bars">
          <view class="bar-row">
            <view class="bar bar-pee" :style="{ width: (d.pee_count * 20) + 'rpx' }"></view>
            <text class="bar-num">{{ d.pee_count }}次小便</text>
          </view>
          <view class="bar-row" v-if="d.poop_count > 0">
            <view class="bar bar-poop" :style="{ width: (d.poop_count * 30) + 'rpx' }"></view>
            <text class="bar-num">{{ d.poop_count }}次大便</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 健康建议 -->
    <view class="section-title">AI 肠道与饮水健康建议</view>
    <view class="advice-card">
      <view class="advice-item">
        <text class="advice-title">💡 晨起排便黄金期</text>
        <text class="advice-body">您通常在 08:00 前后排便，晨起空腹饮用一杯温水可进一步促进肠道蠕动。</text>
      </view>
      <view class="advice-item">
        <text class="advice-title">⏱️ 如厕时间控制</text>
        <text class="advice-body">单次大便平均时长 6 分钟处于健康水平，继续保持勿在马桶上长时间刷手机。</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { api } from '../../api';

const stats = ref<any>(null);

onMounted(async () => {
  try {
    const res = await api.getStatistics(7);
    stats.value = res;
  } catch (e) {
    console.error(e);
  }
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

.score-card {
  background: linear-gradient(135deg, rgba(6, 78, 59, 0.8), rgba(15, 23, 42, 0.9));
  border: 1px solid rgba(16, 185, 129, 0.4);
  border-radius: 28rpx;
  padding: 36rpx;
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30rpx;
}

.score-label {
  font-size: 24rpx;
  color: #a7f3d0;
}

.score-num-row {
  display: flex;
  align-items: baseline;
  gap: 12rpx;
  margin: 10rpx 0;
}

.score-num {
  font-size: 64rpx;
  font-weight: 900;
  color: #ffffff;
}

.score-unit {
  font-size: 24rpx;
  color: #6ee7b7;
}

.score-desc {
  font-size: 22rpx;
  color: #a7f3d0;
}

.score-badge {
  width: 90rpx;
  height: 90rpx;
  border-radius: 45rpx;
  background: rgba(16, 185, 129, 0.3);
  border: 2px solid #10b981;
  display: flex;
  align-items: center;
  justify-content: center;
}

.score-badge-text {
  font-size: 24rpx;
  font-weight: bold;
  color: #ffffff;
}

.stats-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20rpx;
  margin-bottom: 30rpx;
}

.mini-stat {
  background: rgba(15, 23, 42, 0.8);
  border-radius: 20rpx;
  padding: 24rpx;
  border: 1px solid rgba(51, 65, 85, 0.6);
}

.mini-label {
  font-size: 22rpx;
  color: #94a3b8;
  display: block;
}

.mini-val {
  font-size: 36rpx;
  font-weight: bold;
  color: #f1f5f9;
  margin-top: 8rpx;
  display: block;
}

.text-sky { color: #38bdf8; }
.text-orange { color: #f97316; }
.text-emerald { color: #10b981; }

.section-title {
  font-size: 30rpx;
  font-weight: bold;
  color: #f1f5f9;
  margin: 30rpx 0 20rpx 0;
}

.trend-list {
  background: rgba(15, 23, 42, 0.8);
  border-radius: 24rpx;
  padding: 24rpx;
  border: 1px solid rgba(51, 65, 85, 0.6);
}

.trend-item {
  display: flex;
  align-items: center;
  padding: 16rpx 0;
  border-bottom: 1px solid rgba(51, 65, 85, 0.3);
}

.trend-item:last-child {
  border-bottom: none;
}

.trend-date {
  width: 120rpx;
  font-size: 22rpx;
  color: #94a3b8;
}

.trend-bars {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8rpx;
}

.bar-row {
  display: flex;
  align-items: center;
  gap: 12rpx;
}

.bar {
  height: 16rpx;
  border-radius: 8rpx;
  min-width: 20rpx;
}

.bar-pee { background: #38bdf8; }
.bar-poop { background: #f97316; }

.bar-num {
  font-size: 20rpx;
  color: #64748b;
}

.advice-card {
  background: rgba(15, 23, 42, 0.8);
  border-radius: 24rpx;
  padding: 28rpx;
  border: 1px solid rgba(51, 65, 85, 0.6);
  display: flex;
  flex-direction: column;
  gap: 20rpx;
}

.advice-item {
  background: rgba(30, 41, 59, 0.5);
  border-radius: 16rpx;
  padding: 20rpx;
}

.advice-title {
  font-size: 24rpx;
  font-weight: bold;
  color: #f1f5f9;
  display: block;
}

.advice-body {
  font-size: 22rpx;
  color: #94a3b8;
  margin-top: 8rpx;
  display: block;
  line-height: 1.4;
}
</style>
