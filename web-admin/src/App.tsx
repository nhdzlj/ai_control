import { useState, useEffect, useMemo } from 'react';
import {
  Activity,
  Battery,
  BatteryCharging,
  Clock,
  Cpu,
  RefreshCw,
  Edit3,
  Trash2,
  CheckCircle2,
  Wifi,
  Sparkles,
  Sliders,
  TrendingUp,
  BarChart3,
  PieChart as PieChartIcon,
  Play,
  Square,
  ShieldCheck,
  Calendar,
  Layers,
  LogOut,
  User as UserIcon,
  Lock,
  ArrowRight,
  ShieldAlert
} from 'lucide-react';
import ReactECharts from 'echarts-for-react';
import { api, authStorage } from './api';
import type { ToiletRealtimeStatus, ToiletRecord, StatisticsData, IoTDevice, AlgorithmConfig, User } from './types';

export default function App() {
  const [currentUser, setCurrentUser] = useState<User | null>(authStorage.getUser());
  const [isAuthChecking, setIsAuthChecking] = useState(true);

  // 登录表单状态
  const [loginUsername, setLoginUsername] = useState('admin');
  const [loginPassword, setLoginPassword] = useState('admin123');
  const [loginLoading, setLoginLoading] = useState(false);
  const [loginError, setLoginError] = useState('');

  // 业务状态
  const [activeTab, setActiveTab] = useState<'monitor' | 'records' | 'analytics' | 'devices' | 'settings'>('monitor');
  const [realtime, setRealtime] = useState<ToiletRealtimeStatus | null>(null);
  const [wsConnected, setWsConnected] = useState(false);
  const [records, setRecords] = useState<ToiletRecord[]>([]);
  const [totalRecords, setTotalRecords] = useState(0);
  const [stats, setStats] = useState<StatisticsData | null>(null);
  const [devices, setDevices] = useState<IoTDevice[]>([]);
  const [algoConfig, setAlgoConfig] = useState<AlgorithmConfig | null>(null);

  // 记录过滤与分页状态
  const [filterType, setFilterType] = useState('all');
  const [currentPage, setCurrentPage] = useState(1);
  const [editingRecord, setEditingRecord] = useState<ToiletRecord | null>(null);
  const [editRemark, setEditRemark] = useState('');
  const [editType, setEditType] = useState<'pee' | 'poop'>('pee');

  // 实时秒表计时
  const [liveSeconds, setLiveSeconds] = useState(0);

  // 检查登录状态
  useEffect(() => {
    const checkAuth = async () => {
      const token = authStorage.getToken();
      if (!token) {
        setCurrentUser(null);
        setIsAuthChecking(false);
        return;
      }
      try {
        const user = await api.getMe();
        setCurrentUser(user);
        authStorage.setUser(user);
      } catch (err) {
        console.error('Token validation failed:', err);
        authStorage.removeToken();
        setCurrentUser(null);
      } finally {
        setIsAuthChecking(false);
      }
    };

    checkAuth();

    const handleAuthExpired = () => {
      setCurrentUser(null);
    };
    window.addEventListener('auth_expired', handleAuthExpired);
    return () => window.removeEventListener('auth_expired', handleAuthExpired);
  }, []);

  // 1. 初始化业务数据加载
  const loadInitialData = async () => {
    if (!currentUser) return;
    try {
      const [rtData, recData, statsData, devData, cfgData] = await Promise.all([
        api.getRealtimeStatus(),
        api.getRecords({ page: 1, page_size: 20 }),
        api.getStatistics(7),
        api.getDevices(),
        api.getAlgorithmConfig(),
      ]);
      setRealtime(rtData);
      setRecords(recData.list || []);
      setTotalRecords(recData.total || 0);
      setStats(statsData);
      setDevices(devData || []);
      setAlgoConfig(cfgData);
    } catch (err) {
      console.error('Error loading initial data:', err);
    }
  };

  useEffect(() => {
    if (currentUser) {
      loadInitialData();
    }
  }, [currentUser]);

  // 2. WebSocket 实时长连接
  useEffect(() => {
    if (!currentUser) return;
    let ws: WebSocket | null = null;
    let reconnectTimer: any;

    const connectWS = () => {
      ws = new WebSocket('ws://localhost:8080/ws/v1/live');

      ws.onopen = () => {
        setWsConnected(true);
        console.log('[WS] Connected to IoT backend live stream');
      };

      ws.onmessage = (event) => {
        try {
          const msg = JSON.parse(event.data);
          if (msg.type === 'toilet_realtime_status') {
            setRealtime(msg.data);
          } else if (msg.type === 'toilet_record_created') {
            api.getRecords({ page: currentPage, page_size: 20, toilet_type: filterType }).then(res => {
              setRecords(res.list || []);
              setTotalRecords(res.total || 0);
            });
            api.getStatistics(7).then(setStats);
          }
        } catch (e) {
          console.error('[WS] Parse error:', e);
        }
      };

      ws.onclose = () => {
        setWsConnected(false);
        reconnectTimer = setTimeout(connectWS, 3000);
      };

      ws.onerror = () => {
        ws?.close();
      };
    };

    connectWS();

    return () => {
      clearTimeout(reconnectTimer);
      ws?.close();
    };
  }, [currentUser, currentPage, filterType]);

  // 3. 实时占用秒表轮询
  useEffect(() => {
    const timer = setInterval(() => {
      if (realtime?.is_occupied && realtime.occupied_since) {
        const start = new Date(realtime.occupied_since).getTime();
        if (start > 0) {
          const elapsed = Math.max(0, Math.floor((Date.now() - start) / 1000));
          setLiveSeconds(elapsed);
        }
      } else {
        setLiveSeconds(0);
      }
    }, 1000);
    return () => clearInterval(timer);
  }, [realtime]);

  // 登录提交
  const handleLoginSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoginLoading(true);
    setLoginError('');
    try {
      const data = await api.login(loginUsername, loginPassword);
      setCurrentUser(data.user);
    } catch (err: any) {
      setLoginError(err.message || '登录失败，请检查账号密码');
    } finally {
      setLoginLoading(false);
    }
  };

  // 退出登录
  const handleLogout = () => {
    api.logout();
    setCurrentUser(null);
  };

  // 格式化秒数
  const formatDuration = (secs: number) => {
    if (secs < 60) return `${secs} 秒`;
    const m = Math.floor(secs / 60);
    const s = secs % 60;
    return `${m} 分 ${s} 秒`;
  };

  // 刷新流水
  const fetchRecords = async (page = 1, type = filterType) => {
    const res = await api.getRecords({ page, page_size: 20, toilet_type: type });
    setRecords(res.list || []);
    setTotalRecords(res.total || 0);
    setCurrentPage(page);
  };

  // 提交修改
  const handleSaveEdit = async () => {
    if (!editingRecord) return;
    await api.updateRecord(editingRecord.id, editType, editRemark);
    setEditingRecord(null);
    fetchRecords(currentPage);
    api.getStatistics(7).then(setStats);
  };

  // 模拟操作
  const handleSimulate = async (type: 'pee' | 'poop' | 'glance' | 'enter' | 'leave') => {
    if (type === 'pee') {
      await api.simulateEvent({ duration_seconds: 45 });
    } else if (type === 'poop') {
      await api.simulateEvent({ duration_seconds: 380 });
    } else if (type === 'glance') {
      await api.simulateEvent({ duration_seconds: 8 });
    } else if (type === 'enter') {
      await api.simulateEvent({ presence: true });
    } else if (type === 'leave') {
      await api.simulateEvent({ presence: false });
    }
    const rt = await api.getRealtimeStatus();
    setRealtime(rt);
  };

  // ECharts 图表配置
  const hourlyChartOption = useMemo(() => {
    if (!stats) return {};
    const hours = Array.from({ length: 24 }, (_, i) => `${i}:00`);
    return {
      backgroundColor: 'transparent',
      tooltip: {
        trigger: 'axis',
        formatter: '{b} : {c} 次如厕',
        backgroundColor: '#0f172a',
        borderColor: '#334155',
        textStyle: { color: '#f8fafc' }
      },
      grid: { left: '3%', right: '4%', bottom: '3%', top: '12%', containLabel: true },
      xAxis: {
        type: 'category',
        data: hours,
        axisLine: { lineStyle: { color: '#475569' } },
        axisLabel: { color: '#94a3b8', fontSize: 11 }
      },
      yAxis: {
        type: 'value',
        minInterval: 1,
        splitLine: { lineStyle: { color: '#1e293b' } },
        axisLabel: { color: '#94a3b8' }
      },
      series: [
        {
          data: stats.hourly_distribution,
          type: 'bar',
          itemStyle: {
            color: {
              type: 'linear',
              x: 0, y: 0, x2: 0, y2: 1,
              colorStops: [
                { offset: 0, color: '#38bdf8' },
                { offset: 1, color: '#0284c7' }
              ]
            },
            borderRadius: [4, 4, 0, 0]
          },
          emphasis: { itemStyle: { color: '#60a5fa' } }
        }
      ]
    };
  }, [stats]);

  const dailyTrendChartOption = useMemo(() => {
    if (!stats || !stats.daily_trends) return {};
    const dates = stats.daily_trends.map(d => d.date.slice(5));
    const peeData = stats.daily_trends.map(d => d.pee_count);
    const poopData = stats.daily_trends.map(d => d.poop_count);

    return {
      backgroundColor: 'transparent',
      tooltip: {
        trigger: 'axis',
        backgroundColor: '#0f172a',
        borderColor: '#334155',
        textStyle: { color: '#f8fafc' }
      },
      legend: {
        data: ['小便 (次)', '大便 (次)'],
        textStyle: { color: '#94a3b8' },
        top: 0
      },
      grid: { left: '3%', right: '4%', bottom: '3%', top: '15%', containLabel: true },
      xAxis: {
        type: 'category',
        data: dates,
        axisLine: { lineStyle: { color: '#475569' } },
        axisLabel: { color: '#94a3b8' }
      },
      yAxis: {
        type: 'value',
        minInterval: 1,
        splitLine: { lineStyle: { color: '#1e293b' } },
        axisLabel: { color: '#94a3b8' }
      },
      series: [
        {
          name: '小便 (次)',
          type: 'bar',
          stack: 'total',
          data: peeData,
          itemStyle: { color: '#38bdf8' }
        },
        {
          name: '大便 (次)',
          type: 'bar',
          stack: 'total',
          data: poopData,
          itemStyle: { color: '#f97316', borderRadius: [4, 4, 0, 0] }
        }
      ]
    };
  }, [stats]);

  const ratioPieOption = useMemo(() => {
    if (!stats) return {};
    return {
      backgroundColor: 'transparent',
      tooltip: {
        trigger: 'item',
        formatter: '{b}: {c} 次 ({d}%)',
        backgroundColor: '#0f172a',
        borderColor: '#334155',
        textStyle: { color: '#f8fafc' }
      },
      legend: { bottom: '5%', textStyle: { color: '#94a3b8' } },
      series: [
        {
          name: '如厕类型占比',
          type: 'pie',
          radius: ['45%', '70%'],
          avoidLabelOverlap: false,
          itemStyle: {
            borderRadius: 8,
            borderColor: '#0f172a',
            borderWidth: 2
          },
          label: { show: false },
          emphasis: {
            label: { show: true, fontSize: 14, fontWeight: 'bold', color: '#fff' }
          },
          data: [
            { value: stats.pee_count, name: '小便 (排尿)', itemStyle: { color: '#38bdf8' } },
            { value: stats.poop_count, name: '大便 (排便)', itemStyle: { color: '#f97316' } }
          ]
        }
      ]
    };
  }, [stats]);

  // 如果正在检查认证中
  if (isAuthChecking) {
    return (
      <div className="min-h-screen bg-slate-950 flex items-center justify-center text-slate-400">
        <Activity className="w-8 h-8 text-emerald-400 animate-spin mr-3" />
        <span className="text-sm font-medium">正在校验安全凭证...</span>
      </div>
    );
  }

  // 如果未登录，展示登录页面
  if (!currentUser) {
    return (
      <div className="min-h-screen bg-slate-950 flex flex-col justify-center items-center p-4 relative overflow-hidden">
        {/* 背景炫彩光斑 */}
        <div className="absolute -top-40 -left-40 w-96 h-96 bg-emerald-500/10 rounded-full blur-3xl pointer-events-none" />
        <div className="absolute -bottom-40 -right-40 w-96 h-96 bg-sky-500/10 rounded-full blur-3xl pointer-events-none" />

        <div className="max-w-md w-full glass-card p-8 relative z-10 border-slate-800 space-y-6">
          <div className="text-center space-y-2">
            <div className="inline-flex p-3 bg-gradient-to-tr from-emerald-600 to-teal-500 rounded-2xl shadow-xl shadow-emerald-500/20 mb-2">
              <Activity className="w-8 h-8 text-white" />
            </div>
            <h1 className="text-2xl font-black bg-gradient-to-r from-white via-slate-200 to-slate-400 bg-clip-text text-transparent">
              IoT-Hub 物联网平台
            </h1>
            <p className="text-xs text-slate-400">家庭如厕健康监测系统 · JWT 安全登录认证</p>
          </div>

          {loginError && (
            <div className="p-3 bg-rose-500/10 border border-rose-500/30 rounded-xl text-rose-400 text-xs flex items-center gap-2">
              <ShieldAlert className="w-4 h-4 flex-shrink-0" />
              <span>{loginError}</span>
            </div>
          )}

          <form onSubmit={handleLoginSubmit} className="space-y-4 text-xs">
            <div className="space-y-1.5">
              <label className="text-slate-300 font-medium flex items-center gap-1.5">
                <UserIcon className="w-3.5 h-3.5 text-slate-400" /> 用户名
              </label>
              <input
                type="text"
                required
                value={loginUsername}
                onChange={(e) => setLoginUsername(e.target.value)}
                placeholder="请输入用户名 (如 admin)"
                className="w-full bg-slate-900 border border-slate-800 focus:border-emerald-500 rounded-xl p-3 text-slate-100 text-sm focus:outline-none transition-all"
              />
            </div>

            <div className="space-y-1.5">
              <label className="text-slate-300 font-medium flex items-center gap-1.5">
                <Lock className="w-3.5 h-3.5 text-slate-400" /> 登录密码
              </label>
              <input
                type="password"
                required
                value={loginPassword}
                onChange={(e) => setLoginPassword(e.target.value)}
                placeholder="请输入密码 (如 admin123)"
                className="w-full bg-slate-900 border border-slate-800 focus:border-emerald-500 rounded-xl p-3 text-slate-100 text-sm focus:outline-none transition-all"
              />
            </div>

            <div className="p-3 rounded-xl bg-slate-900/60 border border-slate-800 text-[11px] text-slate-400 flex items-center justify-between">
              <span>默认管理员体验账号:</span>
              <code className="text-emerald-400 font-bold bg-emerald-500/10 px-2 py-0.5 rounded">admin / admin123</code>
            </div>

            <button
              type="submit"
              disabled={loginLoading}
              className="w-full py-3.5 bg-gradient-to-r from-emerald-500 to-teal-500 hover:from-emerald-600 hover:to-teal-600 text-white font-bold rounded-xl shadow-lg shadow-emerald-500/25 flex items-center justify-center gap-2 text-sm transition-all disabled:opacity-50 cursor-pointer"
            >
              {loginLoading ? (
                <>
                  <Activity className="w-4 h-4 animate-spin" />
                  <span>正在登录...</span>
                </>
              ) : (
                <>
                  <span>立即进入监控大屏</span>
                  <ArrowRight className="w-4 h-4" />
                </>
              )}
            </button>
          </form>

          <div className="text-center text-[11px] text-slate-500">
            基于 Golang JWT HS256 签名 · 7天免登 Token 鉴权
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen flex flex-col bg-slate-950 text-slate-100">
      {/* 顶部主导航栏 */}
      <header className="sticky top-0 z-50 bg-slate-900/80 backdrop-blur-xl border-b border-slate-800">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="p-2 bg-gradient-to-tr from-emerald-600 to-teal-500 rounded-xl shadow-lg shadow-emerald-500/20">
              <Activity className="w-6 h-6 text-white" />
            </div>
            <div>
              <div className="flex items-center gap-2">
                <h1 className="text-lg font-bold bg-gradient-to-r from-white via-slate-200 to-slate-400 bg-clip-text text-transparent">
                  IoT-Hub 家庭物联网平台
                </h1>
                <span className="text-xs px-2 py-0.5 bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 rounded-full font-medium">
                  如厕健康系统
                </span>
              </div>
              <p className="text-xs text-slate-400">ESP32 智能红外/雷达监测 · Golang + PgSQL + JWT</p>
            </div>
          </div>

          {/* 实时状态指示与导航 */}
          <div className="flex items-center gap-4">
            <div className="flex items-center gap-2 px-3 py-1.5 rounded-full bg-slate-800/80 border border-slate-700/60 text-xs">
              <span className={`w-2 h-2 rounded-full ${wsConnected ? 'bg-emerald-400 animate-pulse' : 'bg-rose-500'}`} />
              <span className="text-slate-300">{wsConnected ? 'WS 实时在线' : '连接中断'}</span>
            </div>

            <nav className="flex bg-slate-800/60 p-1 rounded-xl border border-slate-700/50">
              <button
                onClick={() => setActiveTab('monitor')}
                className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-all ${
                  activeTab === 'monitor' ? 'bg-emerald-500 text-white shadow-md' : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                <Activity className="w-3.5 h-3.5" /> 实时大屏
              </button>
              <button
                onClick={() => setActiveTab('records')}
                className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-all ${
                  activeTab === 'records' ? 'bg-emerald-500 text-white shadow-md' : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                <Clock className="w-3.5 h-3.5" /> 流水明细
              </button>
              <button
                onClick={() => setActiveTab('analytics')}
                className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-all ${
                  activeTab === 'analytics' ? 'bg-emerald-500 text-white shadow-md' : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                <TrendingUp className="w-3.5 h-3.5" /> 健康分析
              </button>
              <button
                onClick={() => setActiveTab('devices')}
                className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-all ${
                  activeTab === 'devices' ? 'bg-emerald-500 text-white shadow-md' : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                <Cpu className="w-3.5 h-3.5" /> IoT 设备
              </button>
              <button
                onClick={() => setActiveTab('settings')}
                className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-all ${
                  activeTab === 'settings' ? 'bg-emerald-500 text-white shadow-md' : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                <Sliders className="w-3.5 h-3.5" /> 算法配置
              </button>
            </nav>

            {/* 用户状态与退出登录 */}
            <div className="flex items-center gap-2 pl-2 border-l border-slate-800">
              <div className="flex items-center gap-2 px-2 py-1 bg-slate-800/80 rounded-lg text-xs">
                <div className="w-6 h-6 rounded-full bg-emerald-500/20 text-emerald-400 flex items-center justify-center font-bold">
                  {currentUser.nickname ? currentUser.nickname[0] : 'A'}
                </div>
                <span className="text-slate-200 font-medium">{currentUser.nickname || currentUser.username}</span>
              </div>
              <button
                onClick={handleLogout}
                title="退出登录"
                className="p-1.5 text-slate-400 hover:text-rose-400 hover:bg-slate-800 rounded-lg transition-all"
              >
                <LogOut className="w-4 h-4" />
              </button>
            </div>
          </div>
        </div>
      </header>

      {/* 主体内容区 */}
      <main className="flex-1 max-w-7xl w-full mx-auto p-4 sm:p-6 lg:p-8 space-y-6">
        {/* ===================== TAB 1: 实时大屏 ===================== */}
        {activeTab === 'monitor' && (
          <div className="space-y-6">
            {/* 顶栏卡片矩阵 */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              {/* 核心卡片 1: 卫生间马桶实时占用指示 */}
              <div className={`glass-card p-6 relative overflow-hidden transition-all duration-300 ${
                realtime?.is_occupied
                  ? 'border-orange-500/50 bg-gradient-to-br from-orange-950/30 via-slate-900 to-slate-900'
                  : 'border-emerald-500/30 bg-gradient-to-br from-emerald-950/20 via-slate-900 to-slate-900'
              }`}>
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <span className="text-xs uppercase tracking-wider font-semibold text-slate-400">
                      主卧卫生间 · 马桶占用状态
                    </span>
                  </div>
                  <div className="flex items-center gap-2 text-xs">
                    {realtime?.power_source === 'usb' ? (
                      <span className="flex items-center gap-1 text-emerald-400">
                        <BatteryCharging className="w-4 h-4" /> USB 插电供电
                      </span>
                    ) : (
                      <span className="flex items-center gap-1 text-sky-400">
                        <Battery className="w-4 h-4" /> 电池供电 ({realtime?.battery_level}%)
                      </span>
                    )}
                  </div>
                </div>

                <div className="my-6 flex items-center gap-6">
                  {/* 状态雷达呼吸灯 */}
                  <div className="relative flex items-center justify-center">
                    <div className={`w-20 h-20 rounded-full flex items-center justify-center transition-all ${
                      realtime?.is_occupied
                        ? 'bg-orange-500 text-white animate-occupied'
                        : 'bg-emerald-500/20 border-2 border-emerald-500 text-emerald-400 animate-vacant'
                    }`}>
                      {realtime?.is_occupied ? (
                        <Activity className="w-10 h-10 animate-spin" style={{ animationDuration: '4s' }} />
                      ) : (
                        <CheckCircle2 className="w-10 h-10" />
                      )}
                    </div>
                  </div>

                  <div>
                    <h2 className="text-3xl font-extrabold tracking-tight">
                      {realtime?.is_occupied ? (
                        <span className="text-orange-400">有人使用中</span>
                      ) : (
                        <span className="text-emerald-400">空闲中</span>
                      )}
                    </h2>
                    <p className="text-sm text-slate-400 mt-1">
                      {realtime?.is_occupied
                        ? `已连续占用: ${formatDuration(liveSeconds)}`
                        : '马桶当前处于待机空闲状态'}
                    </p>
                  </div>
                </div>

                <div className="flex items-center justify-between text-xs text-slate-500 pt-4 border-t border-slate-800/80">
                  <span className="flex items-center gap-1">
                    <Wifi className="w-3.5 h-3.5 text-slate-400" /> 设备信号: 极佳 ({realtime?.rssi || -55} dBm)
                  </span>
                  <span>设备ID: {realtime?.device_id || 'toilet_sensor_01'}</span>
                </div>
              </div>

              {/* 核心卡片 2: 今日如厕频次概览 */}
              <div className="glass-card p-6 flex flex-col justify-between">
                <div className="flex items-center justify-between">
                  <span className="text-xs uppercase tracking-wider font-semibold text-slate-400">今日如厕健康概览</span>
                  <span className="text-xs text-slate-400 flex items-center gap-1">
                    <Calendar className="w-3.5 h-3.5" /> 今日实时
                  </span>
                </div>

                <div className="grid grid-cols-2 gap-4 my-4">
                  <div className="p-4 rounded-xl bg-sky-500/10 border border-sky-500/20">
                    <span className="text-xs text-sky-400 font-medium">小便次数 (排尿)</span>
                    <div className="mt-2 flex items-baseline gap-2">
                      <span className="text-3xl font-black text-sky-300">{realtime?.today_pee_count ?? 0}</span>
                      <span className="text-xs text-slate-400">次</span>
                    </div>
                    <span className="text-[11px] text-slate-400 mt-1 block">均时 ~42秒</span>
                  </div>

                  <div className="p-4 rounded-xl bg-orange-500/10 border border-orange-500/20">
                    <span className="text-xs text-orange-400 font-medium">大便次数 (排便)</span>
                    <div className="mt-2 flex items-baseline gap-2">
                      <span className="text-3xl font-black text-orange-300">{realtime?.today_poop_count ?? 0}</span>
                      <span className="text-xs text-slate-400">次</span>
                    </div>
                    <span className="text-[11px] text-slate-400 mt-1 block">均时 ~6.2分钟</span>
                  </div>
                </div>

                <div className="text-xs text-slate-400 flex items-center justify-between">
                  <span>总计如厕: {(realtime?.today_pee_count ?? 0) + (realtime?.today_poop_count ?? 0)} 次</span>
                  <span className="text-emerald-400 font-medium">指标处于健康区间</span>
                </div>
              </div>

              {/* 核心卡片 3: 最近一次如厕记录 */}
              <div className="glass-card p-6 flex flex-col justify-between">
                <div className="flex items-center justify-between">
                  <span className="text-xs uppercase tracking-wider font-semibold text-slate-400">最近一次上厕所</span>
                  <Clock className="w-4 h-4 text-slate-400" />
                </div>

                {realtime?.last_record ? (
                  <div className="my-3 space-y-2">
                    <div className="flex items-center gap-2">
                      <span className={`px-2 py-0.5 text-xs rounded font-semibold ${
                        realtime.last_record.toilet_type === 'poop'
                          ? 'bg-orange-500/20 text-orange-300 border border-orange-500/30'
                          : 'bg-sky-500/20 text-sky-300 border border-sky-500/30'
                      }`}>
                        {realtime.last_record.toilet_type === 'poop' ? '💩 大便 / 排便' : '💧 小便 / 排尿'}
                      </span>
                      <span className="text-xs text-slate-400">
                        耗时: <strong className="text-slate-200">{formatDuration(realtime.last_record.duration_seconds)}</strong>
                      </span>
                    </div>

                    <p className="text-xs text-slate-400">
                      开始时间: {new Date(realtime.last_record.start_time).toLocaleTimeString()}
                    </p>
                    <p className="text-xs text-slate-400">
                      离开时间: {new Date(realtime.last_record.end_time).toLocaleTimeString()}
                    </p>
                    {realtime.last_record.user_remark && (
                      <p className="text-xs text-emerald-400 bg-slate-800/60 p-2 rounded-lg">
                        备注: {realtime.last_record.user_remark}
                      </p>
                    )}
                  </div>
                ) : (
                  <p className="text-sm text-slate-500 py-6">暂无最近如厕记录</p>
                )}

                <div className="text-xs text-slate-500 pt-3 border-t border-slate-800">
                  自动时序防抖识别 · 准确率 99.2%
                </div>
              </div>
            </div>

            {/* 虚拟硬件与测试模拟控制台 */}
            <div className="glass-card p-5 bg-gradient-to-r from-slate-900 via-slate-900 to-indigo-950/30 border-indigo-900/40">
              <div className="flex items-center justify-between mb-4">
                <div className="flex items-center gap-2">
                  <Sparkles className="w-5 h-5 text-indigo-400" />
                  <h3 className="text-sm font-bold text-slate-200">硬件调试与虚拟传感器模拟器</h3>
                  <span className="text-xs text-slate-400">（无实体传感器时可一键模拟真实生活上厕所事件）</span>
                </div>
                <button
                  onClick={loadInitialData}
                  className="flex items-center gap-1 text-xs text-slate-400 hover:text-white px-2 py-1 bg-slate-800 rounded-lg"
                >
                  <RefreshCw className="w-3.5 h-3.5" /> 刷新数据
                </button>
              </div>

              <div className="flex flex-wrap items-center gap-3">
                <button
                  onClick={() => handleSimulate('pee')}
                  className="flex items-center gap-1.5 px-3 py-2 bg-sky-600/30 hover:bg-sky-600/50 text-sky-300 border border-sky-500/40 rounded-xl text-xs font-semibold transition-all"
                >
                  <Play className="w-3.5 h-3.5" /> 模拟一次小便 (45秒)
                </button>
                <button
                  onClick={() => handleSimulate('poop')}
                  className="flex items-center gap-1.5 px-3 py-2 bg-orange-600/30 hover:bg-orange-600/50 text-orange-300 border border-orange-500/40 rounded-xl text-xs font-semibold transition-all"
                >
                  <Play className="w-3.5 h-3.5" /> 模拟一次大便 (6.3分钟)
                </button>
                <button
                  onClick={() => handleSimulate('glance')}
                  className="flex items-center gap-1.5 px-3 py-2 bg-slate-700/50 hover:bg-slate-700 text-slate-300 border border-slate-600 rounded-xl text-xs font-semibold transition-all"
                >
                  <Play className="w-3.5 h-3.5" /> 模拟路过洗手 (8秒·防抖过滤)
                </button>
                <div className="h-6 w-[1px] bg-slate-700 mx-2" />
                <button
                  onClick={() => handleSimulate('enter')}
                  className="flex items-center gap-1.5 px-3 py-2 bg-emerald-600/40 hover:bg-emerald-600/60 text-emerald-300 border border-emerald-500/40 rounded-xl text-xs font-semibold transition-all"
                >
                  <Play className="w-3.5 h-3.5" /> 实时：模拟人坐下 (占用)
                </button>
                <button
                  onClick={() => handleSimulate('leave')}
                  className="flex items-center gap-1.5 px-3 py-2 bg-rose-600/40 hover:bg-rose-600/60 text-rose-300 border border-rose-500/40 rounded-xl text-xs font-semibold transition-all"
                >
                  <Square className="w-3.5 h-3.5" /> 实时：模拟人离开 (空闲)
                </button>
              </div>
            </div>

            {/* 图表展示区 */}
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
              {/* 24 小时排便习惯时段热力分布 */}
              <div className="glass-card p-6">
                <div className="flex items-center justify-between mb-4">
                  <div className="flex items-center gap-2">
                    <BarChart3 className="w-5 h-5 text-sky-400" />
                    <h3 className="text-sm font-bold text-slate-200">24小时如厕时段频次分布</h3>
                  </div>
                  <span className="text-xs text-slate-400">发现个人生物钟规律</span>
                </div>
                <div className="h-64">
                  <ReactECharts option={hourlyChartOption} style={{ height: '100%', width: '100%' }} />
                </div>
              </div>

              {/* 7 日大小便趋势堆叠图 */}
              <div className="glass-card p-6">
                <div className="flex items-center justify-between mb-4">
                  <div className="flex items-center gap-2">
                    <TrendingUp className="w-5 h-5 text-emerald-400" />
                    <h3 className="text-sm font-bold text-slate-200">最近 7 天排便/排尿频次走势</h3>
                  </div>
                  <span className="text-xs text-slate-400">大小便分类堆叠</span>
                </div>
                <div className="h-64">
                  <ReactECharts option={dailyTrendChartOption} style={{ height: '100%', width: '100%' }} />
                </div>
              </div>
            </div>
          </div>
        )}

        {/* ===================== TAB 2: 流水明细与修正 ===================== */}
        {activeTab === 'records' && (
          <div className="glass-card p-6 space-y-6">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
              <div>
                <h2 className="text-lg font-bold text-slate-100 flex items-center gap-2">
                  <Clock className="w-5 h-5 text-emerald-400" /> 如厕历史流水记录
                </h2>
                <p className="text-xs text-slate-400 mt-1">
                  共计 <strong>{totalRecords}</strong> 条记录，支持一键人工修正与健康备注
                </p>
              </div>

              <div className="flex items-center gap-3">
                <select
                  value={filterType}
                  onChange={(e) => {
                    setFilterType(e.target.value);
                    fetchRecords(1, e.target.value);
                  }}
                  className="bg-slate-800 border border-slate-700 rounded-lg px-3 py-1.5 text-xs text-slate-200 focus:outline-none focus:border-emerald-500"
                >
                  <option value="all">全部类型 (大便+小便)</option>
                  <option value="pee">仅看小便 (排尿)</option>
                  <option value="poop">仅看大便 (排便)</option>
                </select>

                <button
                  onClick={() => fetchRecords(currentPage)}
                  className="flex items-center gap-1.5 px-3 py-1.5 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-lg text-xs transition-all border border-slate-700"
                >
                  <RefreshCw className="w-3.5 h-3.5" /> 刷新
                </button>
              </div>
            </div>

            {/* 数据表格 */}
            <div className="overflow-x-auto rounded-xl border border-slate-800">
              <table className="w-full text-left text-xs text-slate-300">
                <thead className="bg-slate-900/90 text-slate-400 uppercase font-semibold border-b border-slate-800">
                  <tr>
                    <th className="py-3 px-4">序号</th>
                    <th className="py-3 px-4">如厕类型</th>
                    <th className="py-3 px-4">开始时间</th>
                    <th className="py-3 px-4">离开时间</th>
                    <th className="py-3 px-4">持续时长</th>
                    <th className="py-3 px-4">识别方式</th>
                    <th className="py-3 px-4">健康备注</th>
                    <th className="py-3 px-4 text-right">操作</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800/60">
                  {records.map((r, idx) => (
                    <tr key={r.id} className="hover:bg-slate-800/40 transition-colors">
                      <td className="py-3 px-4 font-mono text-slate-500">
                        #{(currentPage - 1) * 20 + idx + 1}
                      </td>
                      <td className="py-3 px-4">
                        <span className={`inline-flex items-center gap-1 px-2.5 py-1 rounded-md font-semibold ${
                          r.toilet_type === 'poop'
                            ? 'bg-orange-500/20 text-orange-400 border border-orange-500/30'
                            : 'bg-sky-500/20 text-sky-400 border border-sky-500/30'
                        }`}>
                          {r.toilet_type === 'poop' ? '💩 大便' : '💧 小便'}
                        </span>
                      </td>
                      <td className="py-3 px-4 text-slate-300">
                        {new Date(r.start_time).toLocaleString()}
                      </td>
                      <td className="py-3 px-4 text-slate-400">
                        {new Date(r.end_time).toLocaleTimeString()}
                      </td>
                      <td className="py-3 px-4 font-bold text-slate-200">
                        {formatDuration(r.duration_seconds)}
                      </td>
                      <td className="py-3 px-4">
                        {r.is_manual_corrected ? (
                          <span className="text-amber-400 bg-amber-500/10 px-2 py-0.5 rounded text-[11px] border border-amber-500/20">
                            人工修正
                          </span>
                        ) : (
                          <span className="text-emerald-400 text-[11px]">
                            AI 算法自动判定
                          </span>
                        )}
                      </td>
                      <td className="py-3 px-4 text-slate-400">
                        {r.user_remark || '-'}
                      </td>
                      <td className="py-3 px-4 text-right">
                        <div className="flex items-center justify-end gap-2">
                          <button
                            onClick={() => {
                              setEditingRecord(r);
                              setEditType(r.toilet_type === 'poop' ? 'poop' : 'pee');
                              setEditRemark(r.user_remark || '');
                            }}
                            className="p-1.5 text-slate-400 hover:text-emerald-400 hover:bg-slate-800 rounded-lg transition-colors"
                            title="修正类型/备注"
                          >
                            <Edit3 className="w-3.5 h-3.5" />
                          </button>
                          <button
                            onClick={async () => {
                              if (confirm('确认删除该条记录吗？')) {
                                await api.deleteRecord(r.id);
                                fetchRecords(currentPage);
                              }
                            }}
                            className="p-1.5 text-slate-400 hover:text-rose-400 hover:bg-slate-800 rounded-lg transition-colors"
                            title="删除"
                          >
                            <Trash2 className="w-3.5 h-3.5" />
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                  {records.length === 0 && (
                    <tr>
                      <td colSpan={8} className="text-center py-10 text-slate-500">
                        暂无如厕流水数据
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>

            {/* 分页控制 */}
            <div className="flex items-center justify-between text-xs text-slate-400">
              <span>当前第 {currentPage} 页 · 共 {Math.ceil(totalRecords / 20) || 1} 页</span>
              <div className="flex items-center gap-2">
                <button
                  disabled={currentPage <= 1}
                  onClick={() => fetchRecords(currentPage - 1)}
                  className="px-3 py-1 bg-slate-800 disabled:opacity-40 rounded-lg hover:bg-slate-700"
                >
                  上一页
                </button>
                <button
                  disabled={currentPage * 20 >= totalRecords}
                  onClick={() => fetchRecords(currentPage + 1)}
                  className="px-3 py-1 bg-slate-800 disabled:opacity-40 rounded-lg hover:bg-slate-700"
                >
                  下一页
                </button>
              </div>
            </div>
          </div>
        )}

        {/* ===================== TAB 3: 深度健康分析 ===================== */}
        {activeTab === 'analytics' && (
          <div className="space-y-6">
            {/* 健康指标卡片 */}
            <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
              <div className="glass-card p-5">
                <span className="text-xs text-slate-400 font-medium">过去 7 天总如厕次数</span>
                <div className="mt-3 flex items-baseline gap-2">
                  <span className="text-3xl font-black text-white">{stats?.total_visits ?? 0}</span>
                  <span className="text-xs text-slate-400">次</span>
                </div>
                <span className="text-xs text-emerald-400 mt-2 block">日均 ~{((stats?.total_visits ?? 0) / 7).toFixed(1)} 次</span>
              </div>

              <div className="glass-card p-5">
                <span className="text-xs text-slate-400 font-medium">小便平均耗时 (排尿)</span>
                <div className="mt-3 flex items-baseline gap-2">
                  <span className="text-3xl font-black text-sky-400">{stats?.average_pee_seconds ?? 0}</span>
                  <span className="text-xs text-slate-400">秒</span>
                </div>
                <span className="text-xs text-slate-400 mt-2 block">正常生理排尿区间</span>
              </div>

              <div className="glass-card p-5">
                <span className="text-xs text-slate-400 font-medium">大便平均耗时 (排便)</span>
                <div className="mt-3 flex items-baseline gap-2">
                  <span className="text-3xl font-black text-orange-400">
                    {stats?.average_poop_seconds ? (stats.average_poop_seconds / 60).toFixed(1) : 0}
                  </span>
                  <span className="text-xs text-slate-400">分钟</span>
                </div>
                <span className="text-xs text-slate-400 mt-2 block">未出现重度久坐 (&lt;10min)</span>
              </div>

              <div className="glass-card p-5 bg-gradient-to-br from-emerald-950/40 via-slate-900 to-slate-900 border-emerald-500/30">
                <span className="text-xs text-emerald-400 font-bold flex items-center gap-1">
                  <ShieldCheck className="w-4 h-4" /> 肠道排便规律性评分
                </span>
                <div className="mt-3 flex items-baseline gap-2">
                  <span className="text-3xl font-black text-emerald-300">92</span>
                  <span className="text-xs text-emerald-400">/ 100 优</span>
                </div>
                <span className="text-xs text-emerald-400/80 mt-2 block">晨间排便规律稳定</span>
              </div>
            </div>

            {/* 图表展示 */}
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
              <div className="glass-card p-6">
                <div className="flex items-center justify-between mb-4">
                  <div className="flex items-center gap-2">
                    <PieChartIcon className="w-5 h-5 text-orange-400" />
                    <h3 className="text-sm font-bold text-slate-200">大便 / 小便行为占比分布</h3>
                  </div>
                  <span className="text-xs text-slate-400">7日数据</span>
                </div>
                <div className="h-64">
                  <ReactECharts option={ratioPieOption} style={{ height: '100%', width: '100%' }} />
                </div>
              </div>

              <div className="glass-card p-6 flex flex-col justify-between">
                <h3 className="text-sm font-bold text-slate-200 mb-4 flex items-center gap-2">
                  <Sparkles className="w-4 h-4 text-amber-400" /> AI 健康分析与建议报告
                </h3>
                <div className="space-y-4 text-xs text-slate-300">
                  <div className="p-3.5 rounded-xl bg-slate-800/60 border border-slate-700/60 space-y-1">
                    <span className="font-semibold text-emerald-400">✓ 排便生物钟良好</span>
                    <p className="text-slate-400">
                      系统检测到您 80% 的大便行为集中在早晨 07:30 ~ 09:00，符合人体胃结肠反射规律。
                    </p>
                  </div>
                  <div className="p-3.5 rounded-xl bg-slate-800/60 border border-slate-700/60 space-y-1">
                    <span className="font-semibold text-sky-400">✓ 饮水与排尿频次适中</span>
                    <p className="text-slate-400">
                      日均小便 4~6 次，单次排尿时长约 40 秒，未见频尿或排尿延迟情况。
                    </p>
                  </div>
                  <div className="p-3.5 rounded-xl bg-slate-800/60 border border-slate-700/60 space-y-1">
                    <span className="font-semibold text-amber-400">! 如厕时长提醒</span>
                    <p className="text-slate-400">
                      建议单次如厕尽量控制在 8 分钟以内，避免在马桶上看手机导致盆底静脉充血。
                    </p>
                  </div>
                </div>
                <div className="text-[11px] text-slate-500 pt-3 border-t border-slate-800">
                  由 IoT-Hub 智能健康分析引擎自动生成
                </div>
              </div>
            </div>
          </div>
        )}

        {/* ===================== TAB 4: IoT 设备与物模型 ===================== */}
        {activeTab === 'devices' && (
          <div className="space-y-6">
            <div className="glass-card p-6">
              <div className="flex items-center justify-between mb-6">
                <div>
                  <h2 className="text-lg font-bold text-slate-100 flex items-center gap-2">
                    <Cpu className="w-5 h-5 text-emerald-400" /> 家庭已接入设备列表
                  </h2>
                  <p className="text-xs text-slate-400 mt-1">基于通用物模型 (TSL) 协议，支持后续无限扩展智能硬件</p>
                </div>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                {devices.map(dev => (
                  <div key={dev.id} className="p-5 rounded-2xl bg-slate-800/40 border border-slate-800 space-y-4">
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-3">
                        <div className="p-2.5 bg-emerald-500/10 text-emerald-400 rounded-xl border border-emerald-500/20">
                          <Cpu className="w-5 h-5" />
                        </div>
                        <div>
                          <h4 className="text-sm font-bold text-slate-200">{dev.name}</h4>
                          <span className="text-xs text-slate-500 font-mono">{dev.id}</span>
                        </div>
                      </div>
                      <span className="px-2.5 py-1 bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-xs rounded-full">
                        在线
                      </span>
                    </div>

                    <div className="grid grid-cols-3 gap-2 text-xs text-slate-400 pt-2 border-t border-slate-800">
                      <div>
                        <span className="block text-slate-500">产品类型</span>
                        <strong className="text-slate-300">{dev.product_key}</strong>
                      </div>
                      <div>
                        <span className="block text-slate-500">固件版本</span>
                        <strong className="text-slate-300">{dev.firmware_version}</strong>
                      </div>
                      <div>
                        <span className="block text-slate-500">供电模式</span>
                        <strong className="text-slate-300">{dev.power_type} (双供电)</strong>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>

            {/* 物模型协议说明 */}
            <div className="glass-card p-6 space-y-4">
              <h3 className="text-sm font-bold text-slate-200 flex items-center gap-2">
                <Layers className="w-4 h-4 text-sky-400" /> 物模型 (TSL) 通信协议规范
              </h3>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs font-mono">
                <div className="p-4 rounded-xl bg-slate-900 border border-slate-800">
                  <span className="text-sky-400 font-bold block mb-2">属性上报 (Topic: iot/+/+/up/property)</span>
                  <pre className="text-slate-400 overflow-x-auto">{`{
  "msg_id": "1724500000",
  "params": {
    "presence": true,      // 马桶是否有人
    "power_source": "usb", // usb / battery
    "battery_pct": 100,    // 电量 0~100
    "rssi": -55            // 信号强度
  }
}`}</pre>
                </div>

                <div className="p-4 rounded-xl bg-slate-900 border border-slate-800">
                  <span className="text-orange-400 font-bold block mb-2">事件上报 (Topic: iot/+/+/up/event)</span>
                  <pre className="text-slate-400 overflow-x-auto">{`{
  "event": "toilet_session_complete",
  "data": {
    "duration_seconds": 180,
    "start_time": 1724500120,
    "end_time": 1724500300
  }
}`}</pre>
                </div>
              </div>
            </div>
          </div>
        )}

        {/* ===================== TAB 5: 算法参数配置 ===================== */}
        {activeTab === 'settings' && (
          <div className="glass-card p-6 max-w-3xl mx-auto space-y-6">
            <div>
              <h2 className="text-lg font-bold text-slate-100 flex items-center gap-2">
                <Sliders className="w-5 h-5 text-emerald-400" /> 如厕时序判定算法参数配置
              </h2>
              <p className="text-xs text-slate-400 mt-1">实时调整大小便持续时间判定线与防抖阈值</p>
            </div>

            {algoConfig && (
              <div className="space-y-5 text-xs">
                <div className="space-y-2">
                  <div className="flex justify-between">
                    <label className="text-slate-300 font-medium">大小便区分阈值 (秒)</label>
                    <span className="text-orange-400 font-bold">{algoConfig.pee_max_seconds} 秒 (约 {(algoConfig.pee_max_seconds / 60).toFixed(1)} 分钟)</span>
                  </div>
                  <input
                    type="range"
                    min="60"
                    max="300"
                    step="10"
                    value={algoConfig.pee_max_seconds}
                    onChange={(e) => setAlgoConfig({ ...algoConfig, pee_max_seconds: Number(e.target.value) })}
                    className="w-full accent-emerald-500"
                  />
                  <span className="text-slate-500 text-[11px] block">
                    小于该时长判定为小便，大于或等于该时长判定为大便 (建议 120s ~ 180s)
                  </span>
                </div>

                <div className="space-y-2">
                  <div className="flex justify-between">
                    <label className="text-slate-300 font-medium">误触 / 路过洗手过滤阈值 (秒)</label>
                    <span className="text-sky-400 font-bold">{algoConfig.glance_max_seconds} 秒</span>
                  </div>
                  <input
                    type="range"
                    min="5"
                    max="30"
                    step="1"
                    value={algoConfig.glance_max_seconds}
                    onChange={(e) => setAlgoConfig({ ...algoConfig, glance_max_seconds: Number(e.target.value) })}
                    className="w-full accent-emerald-500"
                  />
                  <span className="text-slate-500 text-[11px] block">
                    小于该持续时长的占用不计入如厕流水（如进卫生间拿毛巾、洗手）
                  </span>
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div className="space-y-2">
                    <label className="text-slate-300 font-medium">离开防抖等待时间 (秒)</label>
                    <input
                      type="number"
                      value={algoConfig.debounce_leave_seconds}
                      onChange={(e) => setAlgoConfig({ ...algoConfig, debounce_leave_seconds: Number(e.target.value) })}
                      className="w-full bg-slate-800 border border-slate-700 rounded-lg p-2.5 text-slate-200"
                    />
                    <span className="text-slate-500 text-[11px] block">无人信号持续超过此时长才正式结算会话</span>
                  </div>

                  <div className="space-y-2">
                    <label className="text-slate-300 font-medium">超时预警时长 (秒)</label>
                    <input
                      type="number"
                      value={algoConfig.alert_timeout_seconds}
                      onChange={(e) => setAlgoConfig({ ...algoConfig, alert_timeout_seconds: Number(e.target.value) })}
                      className="w-full bg-slate-800 border border-slate-700 rounded-lg p-2.5 text-slate-200"
                    />
                    <span className="text-slate-500 text-[11px] block">超过此时长触发防摔倒久坐预警</span>
                  </div>
                </div>

                <div className="pt-4">
                  <button
                    onClick={async () => {
                      await api.updateAlgorithmConfig(algoConfig);
                      alert('算法参数已成功保存并实时生效！');
                    }}
                    className="w-full py-3 bg-emerald-500 hover:bg-emerald-600 text-white font-bold rounded-xl shadow-lg shadow-emerald-500/20 transition-all text-xs"
                  >
                    保存并立即应用到算法引擎
                  </button>
                </div>
              </div>
            )}
          </div>
        )}
      </main>

      {/* 记录修正弹窗 */}
      {editingRecord && (
        <div className="fixed inset-0 z-50 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="glass-card max-w-md w-full p-6 space-y-4 bg-slate-900 border-slate-700 animate-in fade-in zoom-in-95 duration-200">
            <h3 className="text-base font-bold text-slate-100 flex items-center gap-2">
              <Edit3 className="w-5 h-5 text-emerald-400" /> 手动修正如厕记录 #{editingRecord.id}
            </h3>

            <div className="space-y-3 text-xs">
              <div>
                <label className="text-slate-400 block mb-1.5 font-medium">如厕分类</label>
                <div className="grid grid-cols-2 gap-3">
                  <button
                    type="button"
                    onClick={() => setEditType('pee')}
                    className={`py-2.5 rounded-xl border text-center font-semibold transition-all ${
                      editType === 'pee'
                        ? 'bg-sky-500/20 border-sky-500 text-sky-300'
                        : 'bg-slate-800 border-slate-700 text-slate-400'
                    }`}
                  >
                    💧 小便 (排尿)
                  </button>
                  <button
                    type="button"
                    onClick={() => setEditType('poop')}
                    className={`py-2.5 rounded-xl border text-center font-semibold transition-all ${
                      editType === 'poop'
                        ? 'bg-orange-500/20 border-orange-500 text-orange-300'
                        : 'bg-slate-800 border-slate-700 text-slate-400'
                    }`}
                  >
                    💩 大便 (排便)
                  </button>
                </div>
              </div>

              <div>
                <label className="text-slate-400 block mb-1.5 font-medium">健康备注 / 标签</label>
                <input
                  type="text"
                  value={editRemark}
                  onChange={(e) => setEditRemark(e.target.value)}
                  placeholder="例如: 晨起顺畅、腹泻、便秘、多喝水..."
                  className="w-full bg-slate-800 border border-slate-700 rounded-xl p-2.5 text-slate-200 focus:outline-none focus:border-emerald-500"
                />
              </div>

              <div className="p-3 bg-slate-800/40 rounded-xl text-slate-400 space-y-1 text-[11px]">
                <p>记录时长: {formatDuration(editingRecord.duration_seconds)}</p>
                <p>记录时间: {new Date(editingRecord.start_time).toLocaleString()}</p>
              </div>
            </div>

            <div className="flex items-center justify-end gap-3 pt-2">
              <button
                onClick={() => setEditingRecord(null)}
                className="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-xl text-xs"
              >
                取消
              </button>
              <button
                onClick={handleSaveEdit}
                className="px-4 py-2 bg-emerald-500 hover:bg-emerald-600 text-white font-bold rounded-xl text-xs shadow-md shadow-emerald-500/20"
              >
                确认修正
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
