import { StatusBar } from "../StatusBar";
import { Avatar } from "../Avatar";
import { ChevronRight, Sun, Moon, Monitor, Bell, Lock, Eye, User, Info, Cpu } from "lucide-react";

interface ScreenProps { isDark: boolean; }

const bg = (d: boolean) => (d ? "#0A0A0C" : "#F8F9FA");
const card = (d: boolean) => (d ? "#15151A" : "#FFFFFF");
const text = (d: boolean) => (d ? "#FFFFFF" : "#212529");
const sub = (d: boolean) => (d ? "#7C7C88" : "#868E96");
const border = (d: boolean) => (d ? "#2A2A33" : "#E9ECEF");

function Toggle({ on, isDark }: { on: boolean; isDark: boolean }) {
  return (
    <div style={{ width: 44, height: 26, borderRadius: 13, background: on ? "var(--primary)" : (isDark ? "#3A3A45" : "#ADB5BD"), position: "relative", cursor: "pointer", transition: "background 200ms", flexShrink: 0 }}>
      <div style={{ width: 20, height: 20, borderRadius: 9999, background: "#FFFFFF", position: "absolute", top: 3, left: on ? 21 : 3, transition: "left 200ms", boxShadow: "0 1px 4px rgba(0,0,0,0.2)" }} />
    </div>
  );
}

function SettingRow({ icon, label, desc, value, isDark, danger }: { icon: any; label: string; desc?: string; value?: React.ReactNode; isDark: boolean; danger?: boolean }) {
  const Icon = icon;
  return (
    <div style={{ display: "flex", alignItems: "center", gap: 14, padding: "14px 16px", borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.4)" : "rgba(233,236,239,0.4)"}`, cursor: "pointer" }}>
      {Icon && <Icon size={20} color={danger ? "#FF5A5A" : (isDark ? "#7C7C88" : "#868E96")} />}
      <div style={{ flex: 1 }}>
        <div style={{ fontSize: 15, color: danger ? "#FF5A5A" : text(isDark) }}>{label}</div>
        {desc && <div style={{ fontSize: 12, color: sub(isDark), marginTop: 2 }}>{desc}</div>}
      </div>
      {value || <ChevronRight size={16} color={sub(isDark)} />}
    </div>
  );
}

export function SettingsProfileScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 18, fontWeight: 700, color: text(isDark), flex: 1 }}>我的</span>
      </div>

      {/* Profile header */}
      <div style={{ padding: "24px 20px", display: "flex", alignItems: "center", gap: 16, borderBottom: `1px solid ${border(isDark)}`, cursor: "pointer" }}>
        <Avatar name="Alex" size={72} isDark={isDark} />
        <div style={{ flex: 1 }}>
          <div style={{ fontSize: 20, fontWeight: 700, color: text(isDark) }}>Alex</div>
          <div style={{ fontSize: 13, color: sub(isDark), marginTop: 4 }}>探索型协作者 · ID: duiyou_123456</div>
          <div style={{ fontSize: 12, color: "var(--primary)", marginTop: 4 }}>编辑资料 →</div>
        </div>
        <ChevronRight size={20} color={sub(isDark)} />
      </div>

      {/* Stats */}
      <div style={{ display: "flex", padding: "16px 20px", borderBottom: `1px solid ${border(isDark)}`, gap: 0 }}>
        {[{ num: "7", label: "新朋友" }, { num: "3", label: "破冰中" }, { num: "92%", label: "画像置信度" }].map(s => (
          <div key={s.label} style={{ flex: 1, textAlign: "center" }}>
            <div style={{ fontSize: 20, fontWeight: 700, color: text(isDark) }}>{s.num}</div>
            <div style={{ fontSize: 11, color: sub(isDark), marginTop: 2 }}>{s.label}</div>
          </div>
        ))}
      </div>

      <div style={{ flex: 1, overflowY: "auto" }}>
        <div style={{ padding: "12px 0" }}>
          {[
            { icon: Cpu, label: "AI设置", desc: "AI替身、画像分析、辅助功能" },
            { icon: Lock, label: "隐私设置", desc: "画像可见性、数据管理" },
            { icon: Bell, label: "消息通知", desc: "通知类型、免打扰时段" },
            { icon: Eye, label: "外观", desc: "深色/浅色模式" },
            { icon: Info, label: "关于队友", desc: "版本 1.0.0" },
          ].map(item => <SettingRow key={item.label} icon={item.icon} label={item.label} desc={item.desc} isDark={isDark} />)}
        </div>
        <div style={{ height: 1, background: border(isDark), margin: "8px 0" }} />
        <div>
          <SettingRow icon={null} label="退出登录" isDark={isDark} danger />
        </div>
      </div>
    </div>
  );
}

export function AISettingsScreen({ isDark }: ScreenProps) {
  const settings = [
    { label: "AI替身破冰", desc: "允许AI替身在匹配后代你发起破冰对话", on: true },
    { label: "画像公开", desc: "让匹配对象看到你的人格画像摘要", on: true },
    { label: "对话分析", desc: "AI分析你的对话模式，持续优化画像", on: true },
    { label: "AI辅助建议", desc: "聊天时提供话题推荐和话术润色", on: false },
    { label: "情绪感知", desc: "AI感知对话中的情绪变化", on: true },
    { label: "智能提醒", desc: "AI提醒你与重要朋友互动", on: true },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>AI设置</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "16px 0" }}>
        {settings.map((s) => (
          <div key={s.label} style={{ display: "flex", alignItems: "center", gap: 14, padding: "14px 16px", borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.4)" : "rgba(233,236,239,0.4)"}` }}>
            <div style={{ flex: 1 }}>
              <div style={{ fontSize: 15, color: text(isDark) }}>{s.label}</div>
              <div style={{ fontSize: 12, color: sub(isDark), marginTop: 2 }}>{s.desc}</div>
            </div>
            <Toggle on={s.on} isDark={isDark} />
          </div>
        ))}

        <div style={{ margin: "20px 16px", borderRadius: 12, background: isDark ? "rgba(139,92,246,0.08)" : "rgba(139,92,246,0.04)", border: "1px solid rgba(139,92,246,0.2)", padding: 14 }}>
          <div style={{ fontSize: 12, color: "var(--primary)", fontWeight: 600, marginBottom: 6 }}>✨ AI替身更新时间</div>
          <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057" }}>上次更新：2小时前 · 已发送 2 条消息</div>
          <div style={{ fontSize: 12, color: sub(isDark), marginTop: 4 }}>AI替身会模仿你的语气和风格</div>
        </div>
      </div>
    </div>
  );
}

export function PrivacyScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>隐私设置</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "16px 0" }}>
        <div style={{ padding: "8px 16px 4px", fontSize: 12, fontWeight: 600, color: sub(isDark), letterSpacing: 0.3 }}>画像可见性</div>
        {[
          { label: "完整画像", value: "仅好友" },
          { label: "兴趣标签", value: "公开" },
          { label: "人格摘要", value: "匹配者可见" },
          { label: "记忆回廊", value: "仅自己" },
        ].map(item => (
          <div key={item.label} style={{ display: "flex", alignItems: "center", padding: "14px 16px", borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.4)" : "rgba(233,236,239,0.4)"}` }}>
            <span style={{ fontSize: 15, color: text(isDark), flex: 1 }}>{item.label}</span>
            <div style={{ display: "flex", alignItems: "center", gap: 6 }}>
              <span style={{ fontSize: 13, color: "var(--primary)" }}>{item.value}</span>
              <ChevronRight size={14} color={sub(isDark)} />
            </div>
          </div>
        ))}

        <div style={{ padding: "16px 16px 4px", fontSize: 12, fontWeight: 600, color: sub(isDark), letterSpacing: 0.3 }}>数据管理</div>
        {[
          { label: "导出我的数据", desc: "下载你的所有画像和对话数据" },
          { label: "清除AI学习数据", desc: "重置AI对你的学习记录" },
          { label: "数据收集范围", desc: "控制AI分析的数据类型" },
        ].map(item => (
          <div key={item.label} style={{ padding: "14px 16px", borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.4)" : "rgba(233,236,239,0.4)"}`, cursor: "pointer" }}>
            <div style={{ fontSize: 15, color: text(isDark) }}>{item.label}</div>
            <div style={{ fontSize: 12, color: sub(isDark), marginTop: 2 }}>{item.desc}</div>
          </div>
        ))}

        <div style={{ margin: "20px 16px" }}>
          <div style={{ height: 44, borderRadius: 12, background: isDark ? "rgba(255,90,90,0.12)" : "rgba(255,90,90,0.08)", border: "1px solid rgba(255,90,90,0.25)", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
            <span style={{ fontSize: 14, fontWeight: 500, color: "#FF5A5A" }}>一键删除账号</span>
          </div>
        </div>
      </div>
    </div>
  );
}

export function NotificationSettingsScreen({ isDark }: ScreenProps) {
  const items = [
    { label: "新消息", desc: "聊天消息通知", on: true },
    { label: "匹配通知", desc: "有人喜欢你或匹配成功", on: true },
    { label: "互动通知", desc: "点赞、评论、回应", on: false },
    { label: "AI提醒", desc: "AI建议你联系某位朋友", on: true },
    { label: "系统通知", desc: "应用更新和公告", on: true },
    { label: "破冰进展", desc: "AI替身对话状态更新", on: true },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>通知设置</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "16px 0" }}>
        {items.map(item => (
          <div key={item.label} style={{ display: "flex", alignItems: "center", gap: 14, padding: "14px 16px", borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.4)" : "rgba(233,236,239,0.4)"}` }}>
            <div style={{ flex: 1 }}>
              <div style={{ fontSize: 15, color: text(isDark) }}>{item.label}</div>
              <div style={{ fontSize: 12, color: sub(isDark), marginTop: 2 }}>{item.desc}</div>
            </div>
            <Toggle on={item.on} isDark={isDark} />
          </div>
        ))}

        <div style={{ padding: "16px 16px 8px", fontSize: 12, fontWeight: 600, color: sub(isDark), letterSpacing: 0.3 }}>免打扰时段</div>
        <div style={{ margin: "0 16px", borderRadius: 12, background: card(isDark), border: `1px solid ${border(isDark)}`, overflow: "hidden" }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", padding: "14px 16px" }}>
            <span style={{ fontSize: 15, color: text(isDark) }}>启用免打扰</span>
            <Toggle on={true} isDark={isDark} />
          </div>
          <div style={{ height: 1, background: border(isDark) }} />
          <div style={{ display: "flex", alignItems: "center", padding: "14px 16px" }}>
            <span style={{ fontSize: 15, color: text(isDark), flex: 1 }}>时段</span>
            <span style={{ fontSize: 14, color: "var(--primary)" }}>22:00 - 08:00</span>
          </div>
        </div>
      </div>
    </div>
  );
}

export function AppearanceScreen({ isDark }: ScreenProps) {
  const themes = [
    { id: "dark", label: "深色模式", Icon: Moon, active: isDark },
    { id: "light", label: "浅色模式", Icon: Sun, active: !isDark },
    { id: "auto", label: "跟随系统", Icon: Monitor, active: false },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>外观</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: 16 }}>
        <div style={{ fontSize: 13, color: sub(isDark), marginBottom: 16 }}>选择你喜欢的界面风格，切换时有200ms过渡动画</div>

        <div style={{ display: "flex", gap: 12, marginBottom: 24 }}>
          {themes.map(({ id, label, Icon, active }) => (
            <div
              key={id}
              style={{
                flex: 1, borderRadius: 12, padding: "16px 8px",
                background: active ? (isDark ? "rgba(139,92,246,0.12)" : "rgba(139,92,246,0.08)") : card(isDark),
                border: `${active ? 2 : 1}px solid ${active ? "var(--primary)" : border(isDark)}`,
                display: "flex", flexDirection: "column", alignItems: "center", gap: 8, cursor: "pointer",
              }}
            >
              <Icon size={24} color={active ? "var(--primary)" : sub(isDark)} />
              <span style={{ fontSize: 12, color: active ? "var(--primary)" : sub(isDark), fontWeight: active ? 600 : 400, textAlign: "center" }}>{label}</span>
            </div>
          ))}
        </div>

        {/* Preview */}
        <div style={{ borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, overflow: "hidden", marginBottom: 16 }}>
          <div style={{ padding: 14, borderBottom: `1px solid ${border(isDark)}` }}>
            <div style={{ fontSize: 13, fontWeight: 600, color: text(isDark) }}>实时预览</div>
          </div>
          <div style={{ padding: 14 }}>
            <div style={{ display: "flex", gap: 10, marginBottom: 10 }}>
              <div style={{ width: 36, height: 36, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center" }}>
                <span style={{ fontSize: 16 }}>🤖</span>
              </div>
              <div style={{ borderRadius: "4px 18px 18px 18px", padding: "8px 12px", background: "linear-gradient(135deg, var(--primary), var(--brand-700))", maxWidth: 200 }}>
                <span style={{ fontSize: 13, color: "#FFFFFF" }}>你好！这是深色/浅色模式预览</span>
              </div>
            </div>
            <div style={{ display: "flex", justifyContent: "flex-end" }}>
              <div style={{ borderRadius: "18px 4px 18px 18px", padding: "8px 12px", background: "var(--primary)", maxWidth: 200 }}>
                <span style={{ fontSize: 13, color: "#FFFFFF" }}>看起来不错！</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export function AboutScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>关于队友</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto" }}>
        <div style={{ padding: "40px 20px 32px", display: "flex", flexDirection: "column", alignItems: "center", gap: 12, borderBottom: `1px solid ${border(isDark)}` }}>
          <div style={{ width: 80, height: 80, borderRadius: 20, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", boxShadow: "0 8px 24px rgba(139,92,246,0.4)" }}>
            <span style={{ fontSize: 36 }}>🤝</span>
          </div>
          <div style={{ fontSize: 22, fontWeight: 800, color: text(isDark) }}>队友</div>
          <div style={{ borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "4px 12px" }}>
            <span style={{ fontSize: 13, color: sub(isDark) }}>版本 1.0.0 (Build 100)</span>
          </div>
          <div style={{ fontSize: 13, color: sub(isDark) }}>AI原生社交 · Design System v1.0.0-r1</div>
        </div>

        <div style={{ padding: "12px 0" }}>
          {[
            { label: "用户协议", value: "" },
            { label: "隐私政策", value: "" },
            { label: "开源许可", value: "" },
            { label: "检查更新", value: "已是最新版本" },
            { label: "意见反馈", value: "" },
          ].map(item => (
            <div key={item.label} style={{ display: "flex", alignItems: "center", padding: "14px 16px", borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.4)" : "rgba(233,236,239,0.4)"}`, cursor: "pointer" }}>
              <span style={{ fontSize: 15, color: text(isDark), flex: 1 }}>{item.label}</span>
              {item.value ? (
                <span style={{ fontSize: 13, color: sub(isDark) }}>{item.value}</span>
              ) : (
                <ChevronRight size={16} color={sub(isDark)} />
              )}
            </div>
          ))}
        </div>

        <div style={{ padding: "24px 20px", textAlign: "center" }}>
          <div style={{ fontSize: 12, color: sub(isDark) }}>Made with ❤️ by Duiyou Team</div>
          <div style={{ fontSize: 11, color: isDark ? "#3A3A45" : "#DEE2E6", marginTop: 4 }}>© 2025 Duiyou. All rights reserved.</div>
        </div>
      </div>
    </div>
  );
}
