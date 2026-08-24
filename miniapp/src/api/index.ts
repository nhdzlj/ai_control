// 移动端/小程序 API 封装 (带 JWT 认证支持)

const BASE_URL = "http://localhost:8080/api/v1";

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
  last_record?: any;
}

export const request = <T = any>(url: string, method: 'GET' | 'POST' | 'PUT' | 'DELETE' = 'GET', data?: any): Promise<T> => {
  return new Promise((resolve, reject) => {
    const token = uni.getStorageSync('iot_token');
    const header: Record<string, string> = {
      'Content-Type': 'application/json'
    };
    if (token) {
      header['Authorization'] = `Bearer ${token}`;
    }

    uni.request({
      url: `${BASE_URL}${url}`,
      method,
      data,
      header,
      success: (res) => {
        const body: any = res.data;
        if (res.statusCode === 401) {
          uni.removeStorageSync('iot_token');
        }
        if (body && body.code === 0) {
          resolve(body.data);
        } else {
          resolve(body?.data || body);
        }
      },
      fail: (err) => {
        reject(err);
      }
    });
  });
};

export const api = {
  // 登录
  login: async (username = 'admin', password = 'admin123') => {
    const res: any = await request('/auth/login', 'POST', { username, password });
    if (res && res.token) {
      uni.setStorageSync('iot_token', res.token);
      uni.setStorageSync('iot_user', JSON.stringify(res.user));
    }
    return res;
  },

  getMe: () => request('/auth/me'),

  getRealtimeStatus: async (deviceId = 'toilet_sensor_01') => {
    // 如果本地没有 token，先自动静默登录默认用户
    if (!uni.getStorageSync('iot_token')) {
      await api.login();
    }
    return request<ToiletRealtimeStatus>(`/toilet/realtime?device_id=${deviceId}`);
  },

  getRecords: async (params: any = {}) => {
    if (!uni.getStorageSync('iot_token')) {
      await api.login();
    }
    let query = '';
    const keys = Object.keys(params);
    if (keys.length > 0) {
      query = '?' + keys.map(k => `${k}=${encodeURIComponent(params[k])}`).join('&');
    }
    return request<{ list: any[]; total: number }>(`/toilet/records${query}`);
  },

  updateRecord: (id: number, toiletType: string, remark: string) =>
    request(`/toilet/records/${id}`, 'PUT', { toilet_type: toiletType, user_remark: remark }),

  getStatistics: async (days = 7) => {
    if (!uni.getStorageSync('iot_token')) {
      await api.login();
    }
    return request(`/toilet/statistics?days=${days}`);
  },

  simulateEvent: (params: { device_id?: string; presence?: boolean; duration_seconds?: number }) =>
    request(`/toilet/simulate`, 'POST', params),

  getAlgorithmConfig: () =>
    request(`/config/algorithm`),

  updateAlgorithmConfig: (cfg: any) =>
    request(`/config/algorithm`, 'PUT', cfg)
};
