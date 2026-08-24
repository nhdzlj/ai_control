<template>
  <view class="container">
    <view class="header">
      <text class="page-title">设备与算法设置</text>
      <text class="page-sub">ESP32 硬件参数与智能判定阈值</text>
    </view>

    <!-- 设备信息卡 -->
    <view class="device-card">
      <view class="dev-top">
        <view class="dev-info">
          <text class="dev-name">主卧卫生间马桶传感器</text>
          <text class="dev-id">ID: toilet_sensor_01</text>
        </view>
        <view class="dev-status-tag">在线</view>
      </view>

      <view class="dev-props">
        <view class="prop-item">
          <text class="prop-k">供电方式</text>
          <text class="prop-v">USB/锂电双模</text>
        </view>
        <view class="prop-item">
          <text class="prop-k">电池电量</text>
          <text class="prop-v text-emerald">100% (满电)</text>
        </view>
        <view class="prop-item">
          <text class="prop-k">固件版本</text>
          <text class="prop-v">v1.0.0</text>
        </view>
      </view>
    </view>

    <!-- 算法阈值调优 -->
    <view class="section-title">算法时序判定阈值设置</view>
    <view class="setting-card" v-if="algoConfig">
      <view class="setting-item">
        <view class="setting-row">
          <text class="setting-label">大小便时间分界线</text>
          <text class="setting-val text-orange">{{ algoConfig.pee_max_seconds }} 秒 ({{ (algoConfig.pee_max_seconds / 60).toFixed(1) }}分钟)</text>
        </view>
        <slider
          :min="60"
          :max="300"
          :step="10"
          :value="algoConfig.pee_max_seconds"
          activeColor="#10b981"
          backgroundColor="#334155"
          block-size="18"
          @change="(e: any) => algoConfig.pee_max_seconds = e.detail.value"
        />
        <text class="setting-desc">持续占用时间小于此时长判定为小便，大于等于判定为大便</text>
      </view>

      <view class="setting-item">
        <view class="setting-row">
          <text class="setting-label">路过/洗手误触过滤</text>
          <text class="setting-val text-sky">{{ algoConfig.glance_max_seconds }} 秒</text>
        </view>
        <slider
          :min="5"
          :max="30"
          :step="1"
          :value="algoConfig.glance_max_seconds"
          activeColor="#10b981"
          backgroundColor="#334155"
          block-size="18"
          @change="(e: any) => algoConfig.glance_max_seconds = e.detail.value"
        />
        <text class="setting-desc">占用时长小于此时长自动过滤，不计入如厕流水</text>
      </view>

      <button class="btn-save" @click="saveConfig">保存并应用到算法引擎</button>
    </view>

    <!-- 关于与扩展 -->
    <view class="section-title">平台扩展与物模型</view>
    <view class="about-card">
      <text class="about-text">当前系统支持通过 MQTT 与标准物模型 (TSL) 接入任意温湿度计、门窗磁、环境传感器等智能家居硬件。</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { api } from '../../api';

const algoConfig = ref<any>(null);

const fetchConfig = async () => {
  try {
    const res = await api.getAlgorithmConfig();
    algoConfig.value = res;
  } catch (e) {
    console.error(e);
  }
};

const saveConfig = async () => {
  if (!algoConfig.value) return;
  await api.updateAlgorithmConfig(algoConfig.value);
  uni.showToast({ title: '参数保存成功', icon: 'success' });
};

onMounted(() => {
  fetchConfig();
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

.device-card {
  background: rgba(15, 23, 42, 0.8);
  border-radius: 24rpx;
  padding: 28rpx;
  border: 1px solid rgba(51, 65, 85, 0.6);
  margin-bottom: 30rpx;
}

.dev-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20rpx;
}

.dev-name {
  font-size: 28rpx;
  font-weight: bold;
  color: #f1f5f9;
  display: block;
}

.dev-id {
  font-size: 20rpx;
  color: #64748b;
  font-family: monospace;
  margin-top: 4rpx;
  display: block;
}

.dev-status-tag {
  background: rgba(16, 185, 129, 0.15);
  color: #10b981;
  border: 1px solid rgba(16, 185, 129, 0.3);
  font-size: 20rpx;
  padding: 4rpx 14rpx;
  border-radius: 20rpx;
}

.dev-props {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 12rpx;
  padding-top: 20rpx;
  border-top: 1px solid rgba(51, 65, 85, 0.4);
}

.prop-k {
  font-size: 20rpx;
  color: #64748b;
  display: block;
}

.prop-v {
  font-size: 22rpx;
  color: #e2e8f0;
  font-weight: bold;
  margin-top: 4rpx;
  display: block;
}

.text-emerald { color: #10b981; }
.text-orange { color: #f97316; }
.text-sky { color: #38bdf8; }

.section-title {
  font-size: 30rpx;
  font-weight: bold;
  color: #f1f5f9;
  margin: 30rpx 0 20rpx 0;
}

.setting-card {
  background: rgba(15, 23, 42, 0.8);
  border-radius: 24rpx;
  padding: 28rpx;
  border: 1px solid rgba(51, 65, 85, 0.6);
  display: flex;
  flex-direction: column;
  gap: 28rpx;
}

.setting-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8rpx;
}

.setting-label {
  font-size: 24rpx;
  color: #e2e8f0;
  font-weight: bold;
}

.setting-val {
  font-size: 24rpx;
  font-weight: bold;
}

.setting-desc {
  font-size: 20rpx;
  color: #64748b;
  display: block;
  margin-top: 4rpx;
}

.btn-save {
  background: #10b981;
  color: #ffffff;
  font-size: 26rpx;
  font-weight: bold;
  border-radius: 18rpx;
  padding: 16rpx 0;
  margin-top: 10rpx;
  border: none;
}

.about-card {
  background: rgba(15, 23, 42, 0.6);
  border-radius: 20rpx;
  padding: 24rpx;
  border: 1px solid rgba(51, 65, 85, 0.4);
}

.about-text {
  font-size: 22rpx;
  color: #94a3b8;
  line-height: 1.5;
}
</style>
