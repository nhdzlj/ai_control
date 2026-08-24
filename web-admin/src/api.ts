import type { ToiletRealtimeStatus, ToiletRecord, StatisticsData, IoTDevice, AlgorithmConfig, User } from './types';

const API_BASE = 'http://localhost:8080/api/v1';

// 认证辅助函数
export const authStorage = {
  getToken(): string | null {
    return localStorage.getItem('iot_hub_token');
  },
  setToken(token: string) {
    localStorage.setItem('iot_hub_token', token);
  },
  removeToken() {
    localStorage.removeItem('iot_hub_token');
    localStorage.removeItem('iot_hub_user');
  },
  getUser(): User | null {
    const str = localStorage.getItem('iot_hub_user');
    return str ? JSON.parse(str) : null;
  },
  setUser(user: User) {
    localStorage.setItem('iot_hub_user', JSON.stringify(user));
  }
};

async function customFetch(url: string, options: RequestInit = {}) {
  const token = authStorage.getToken();
  const headers = new Headers(options.headers || {});
  if (token) {
    headers.set('Authorization', `Bearer ${token}`);
  }
  if (!headers.has('Content-Type') && options.body && typeof options.body === 'string') {
    headers.set('Content-Type', 'application/json');
  }

  const res = await fetch(url, { ...options, headers });
  if (res.status === 401) {
    authStorage.removeToken();
    window.dispatchEvent(new Event('auth_expired'));
    throw new Error('登录凭证已失效，请重新登录');
  }
  return res;
}

export const api = {
  // 1. 登录
  async login(username: string, password: string): Promise<{ token: string; user: User }> {
    const res = await fetch(`${API_BASE}/auth/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password }),
    });
    const json = await res.json();
    if (json.code !== 0) {
      throw new Error(json.msg || '登录失败');
    }
    authStorage.setToken(json.data.token);
    authStorage.setUser(json.data.user);
    return json.data;
  },

  // 2. 注册
  async register(username: string, password: string, nickname?: string): Promise<{ token: string; user: User }> {
    const res = await fetch(`${API_BASE}/auth/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password, nickname }),
    });
    const json = await res.json();
    if (json.code !== 0) {
      throw new Error(json.msg || '注册失败');
    }
    authStorage.setToken(json.data.token);
    authStorage.setUser(json.data.user);
    return json.data;
  },

  // 3. 获取当前用户信息
  async getMe(): Promise<User> {
    const res = await customFetch(`${API_BASE}/auth/me`);
    const json = await res.json();
    return json.data;
  },

  // 4. 退出登录
  logout() {
    authStorage.removeToken();
  },

  // 5. 获取实时状态
  async getRealtimeStatus(deviceId = 'toilet_sensor_01'): Promise<ToiletRealtimeStatus> {
    const res = await customFetch(`${API_BASE}/toilet/realtime?device_id=${deviceId}`);
    const json = await res.json();
    return json.data;
  },

  // 6. 查询如厕流水
  async getRecords(params: {
    page?: number;
    page_size?: number;
    toilet_type?: string;
    start_date?: string;
    end_date?: string;
  } = {}): Promise<{ list: ToiletRecord[]; total: number }> {
    const query = new URLSearchParams();
    if (params.page) query.set('page', params.page.toString());
    if (params.page_size) query.set('page_size', params.page_size.toString());
    if (params.toilet_type) query.set('toilet_type', params.toilet_type);
    if (params.start_date) query.set('start_date', params.start_date);
    if (params.end_date) query.set('end_date', params.end_date);

    const res = await customFetch(`${API_BASE}/toilet/records?${query.toString()}`);
    const json = await res.json();
    return json.data;
  },

  // 7. 修正如厕记录
  async updateRecord(id: number, toiletType: string, remark: string): Promise<ToiletRecord> {
    const res = await customFetch(`${API_BASE}/toilet/records/${id}`, {
      method: 'PUT',
      body: JSON.stringify({ toilet_type: toiletType, user_remark: remark }),
    });
    const json = await res.json();
    return json.data;
  },

  // 8. 删除记录
  async deleteRecord(id: number): Promise<void> {
    await customFetch(`${API_BASE}/toilet/records/${id}`, { method: 'DELETE' });
  },

  // 9. 统计数据
  async getStatistics(days = 7): Promise<StatisticsData> {
    const res = await customFetch(`${API_BASE}/toilet/statistics?days=${days}`);
    const json = await res.json();
    return json.data;
  },

  // 10. 模拟传感器事件
  async simulateEvent(params: {
    device_id?: string;
    presence?: boolean;
    duration_seconds?: number;
  }): Promise<void> {
    await customFetch(`${API_BASE}/toilet/simulate`, {
      method: 'POST',
      body: JSON.stringify({
        device_id: params.device_id || 'toilet_sensor_01',
        presence: params.presence,
        duration_seconds: params.duration_seconds,
      }),
    });
  },

  // 11. 设备列表
  async getDevices(): Promise<IoTDevice[]> {
    const res = await customFetch(`${API_BASE}/devices`);
    const json = await res.json();
    return json.data;
  },

  // 12. 获取算法配置
  async getAlgorithmConfig(): Promise<AlgorithmConfig> {
    const res = await customFetch(`${API_BASE}/config/algorithm`);
    const json = await res.json();
    return json.data;
  },

  // 13. 更新算法配置
  async updateAlgorithmConfig(cfg: AlgorithmConfig): Promise<void> {
    await customFetch(`${API_BASE}/config/algorithm`, {
      method: 'PUT',
      body: JSON.stringify(cfg),
    });
  }
};
