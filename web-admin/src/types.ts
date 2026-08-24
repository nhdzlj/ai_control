export interface User {
  id: number;
  username: string;
  nickname: string;
  role: string;
  avatar?: string;
}

export interface ToiletRecord {
  id: number;
  device_id: string;
  start_time: string;
  end_time: string;
  duration_seconds: number;
  toilet_type: 'pee' | 'poop' | 'glance';
  raw_toilet_type: string;
  is_manual_corrected: boolean;
  user_remark: string;
  created_at: string;
}

export interface ToiletRealtimeStatus {
  device_id: string;
  is_occupied: boolean;
  occupied_since: string;
  current_duration: number;
  battery_level: number;
  power_source: string;
  rssi: number;
  is_online: boolean;
  today_pee_count: number;
  today_poop_count: number;
  last_record?: ToiletRecord;
}

export interface DailyTrend {
  date: string;
  pee_count: number;
  poop_count: number;
  total_duration: number;
}

export interface StatisticsData {
  total_visits: number;
  pee_count: number;
  poop_count: number;
  average_pee_seconds: number;
  average_poop_seconds: number;
  hourly_distribution: number[];
  daily_trends: DailyTrend[];
}

export interface IoTDevice {
  id: string;
  product_key: string;
  name: string;
  is_online: boolean;
  power_type: string;
  battery_level: number;
  firmware_version: string;
  location: string;
  last_seen_at: string;
}

export interface AlgorithmConfig {
  glance_max_seconds: number;
  pee_max_seconds: number;
  alert_timeout_seconds: number;
  debounce_leave_seconds: number;
  debounce_enter_seconds: number;
}
