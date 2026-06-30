import { StatusBar } from "../StatusBar";
import { Avatar } from "../Avatar";
import { Bell, BellOff } from "lucide-react";

interface ScreenProps { isDark: boolean; }

const bg = (d: boolean) => (d ? "#0A0A0C" : "#F8F9FA");
const card = (d: boolean) => (d ? "#15151A" : "#FFFFFF");
const text = (d: boolean) => (d ? "#FFFFFF" : "#212529");
const sub = (d: boolean) => (d ? "#7C7C88" : "#868E96");
const border = (d: boolean) => (d ? "#2A2A33" : "#E9ECEF");

function Toggle({ on, isDark }: { on: boolean; isDark: boolean }) {
  return (
    <div style={{ width: 44, height: 26, borderRadius: 13, background: on ? "var(--primary)" : (isDark ? "#3A3A45" : "#ADB5BD"), position: "relative", cursor: "pointer", flexShrink: 0 }}>
      <div style={{ width: 20, height: 20, borderRadius: 9999, background: "#FFFFFF", position: "absolute", top: 3, left: on ? 21 : 3, transition: "left 200ms", boxShadow: "0 1px 4px rgba(0,0,0,0.2)" }} />
    </div>
  );
}

export function NotificationCenterScreen({ isDark }: ScreenProps) {
  const tags = ["全部", "消息", "匹配", "互动", "系统"];
  const notifications = [
    { type: "match", icon: "💫", title: "新的匹配！", body: "你和晴晴的契合度达到 76%，要开始破冰吗？", time: "刚刚", unread: true },
    { type: "message", icon: "💬", title: "小美 发来消息", body: "「好啊！明天10点在地铁站集合？」", time: "5分钟前", unread: true },
    { type: "ai", icon: "🤖", title: "AI替身更新", body: "AI替身已代你发送了2条破冰消息", time: "1小时前", unread: true },
    { type: "interaction", icon: "❤️", title: "阿杰 给你点赞了", body: "赞了你的动态「游戏对战的快乐」", time: "2小时前", unread: false },
    { type: "system", icon: "⚙️", title: "画像更新完成", body: "新增「竞技控」标签，置信度88%", time: "昨天", unread: false },
    { type: "match", icon: "🔥", title: "破冰进展", body: "与小美的AI破冰已进入第3轮，即将接管", time: "昨天", unread: false },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 18, fontWeight: 700, color: text(isDark), flex: 1 }}>通知</span>
        <div style={{ fontSize: 13, color: "var(--primary)", cursor: "pointer" }}>全部已读</div>
      </div>

      {/* Tag filter */}
      <div style={{ display: "flex", gap: 8, padding: "10px 16px", overflowX: "auto", borderBottom: `1px solid ${border(isDark)}` }}>
        {tags.map((tag, i) => (
          <div
            key={tag}
            style={{
              borderRadius: 9999, padding: "5px 14px", whiteSpace: "nowrap",
              background: i === 0 ? "var(--primary)" : (isDark ? "#1E1E25" : "#F1F3F5"),
              cursor: "pointer",
            }}
          >
            <span style={{ fontSize: 13, color: i === 0 ? "#FFFFFF" : sub(isDark), fontWeight: i === 0 ? 600 : 400 }}>{tag}</span>
          </div>
        ))}
      </div>

      <div style={{ flex: 1, overflowY: "auto" }}>
        {notifications.map((n, i) => (
          <div
            key={i}
            style={{
              display: "flex", alignItems: "flex-start", gap: 12, padding: "14px 16px",
              borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.4)" : "rgba(233,236,239,0.4)"}`,
              background: n.unread ? (isDark ? "rgba(139,92,246,0.04)" : "rgba(139,92,246,0.02)") : "transparent",
            }}
          >
            {/* Icon */}
            <div style={{ width: 44, height: 44, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center", flexShrink: 0 }}>
              <span style={{ fontSize: 22 }}>{n.icon}</span>
            </div>
            <div style={{ flex: 1 }}>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", marginBottom: 3 }}>
                <span style={{ fontSize: 14, fontWeight: 600, color: text(isDark) }}>{n.title}</span>
                <span style={{ fontSize: 11, color: sub(isDark), marginLeft: 8, flexShrink: 0 }}>{n.time}</span>
              </div>
              <div style={{ fontSize: 13, color: sub(isDark), lineHeight: 1.5 }}>{n.body}</div>
            </div>
            {n.unread && (
              <div style={{ width: 8, height: 8, borderRadius: 9999, background: "#E03131", marginTop: 4, flexShrink: 0 }} />
            )}
          </div>
        ))}
      </div>
    </div>
  );
}

export function NotificationEmptyScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 18, fontWeight: 700, color: text(isDark) }}>通知</span>
      </div>
      <div style={{ flex: 1, display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", gap: 20 }}>
        <div style={{ width: 100, height: 100, borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center" }}>
          <BellOff size={44} color={isDark ? "#3A3A45" : "#DEE2E6"} />
        </div>
        <div style={{ textAlign: "center" }}>
          <div style={{ fontSize: 18, fontWeight: 700, color: text(isDark) }}>暂无通知</div>
          <div style={{ fontSize: 14, color: sub(isDark), marginTop: 6 }}>当有新消息或匹配时，这里会第一时间通知你</div>
        </div>
      </div>
    </div>
  );
}

export function NotificationSettingsExpandedScreen({ isDark }: ScreenProps) {
  const items = [
    { label: "新消息提醒", desc: "聊天消息推送通知", on: true },
    { label: "匹配通知", desc: "有人喜欢你或新匹配", on: true },
    { label: "互动通知", desc: "点赞评论回应等", on: false },
    { label: "AI替身更新", desc: "破冰状态变化通知", on: true },
    { label: "系统公告", desc: "版本更新和功能通知", on: true },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>通知偏好设置</span>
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

        <div style={{ padding: "16px 16px 8px", fontSize: 12, fontWeight: 600, color: sub(isDark), letterSpacing: 0.5 }}>免打扰时段</div>
        <div style={{ margin: "0 16px", borderRadius: 12, background: card(isDark), border: `1px solid ${border(isDark)}`, overflow: "hidden" }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", padding: "14px 16px", borderBottom: `1px solid ${border(isDark)}` }}>
            <span style={{ fontSize: 15, color: text(isDark) }}>启用免打扰</span>
            <Toggle on={true} isDark={isDark} />
          </div>
          <div style={{ display: "flex", gap: 12, padding: "14px 16px" }}>
            <div style={{ flex: 1, borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "10px 12px", textAlign: "center" }}>
              <div style={{ fontSize: 11, color: sub(isDark) }}>开始</div>
              <div style={{ fontSize: 16, fontWeight: 700, color: text(isDark), marginTop: 2 }}>22:00</div>
            </div>
            <div style={{ display: "flex", alignItems: "center" }}>
              <span style={{ fontSize: 14, color: sub(isDark) }}>→</span>
            </div>
            <div style={{ flex: 1, borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "10px 12px", textAlign: "center" }}>
              <div style={{ fontSize: 11, color: sub(isDark) }}>结束</div>
              <div style={{ fontSize: 16, fontWeight: 700, color: text(isDark), marginTop: 2 }}>08:00</div>
            </div>
          </div>
        </div>

        {/* Preview */}
        <div style={{ margin: "20px 16px", padding: 14, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5" }}>
          <div style={{ fontSize: 12, color: sub(isDark), marginBottom: 10 }}>推送预览示例</div>
          <div style={{ display: "flex", alignItems: "flex-start", gap: 10, padding: "10px 12px", borderRadius: 8, background: isDark ? "#2A2A33" : "#FFFFFF" }}>
            <span style={{ fontSize: 20 }}>💫</span>
            <div>
              <div style={{ fontSize: 13, fontWeight: 600, color: text(isDark) }}>队友 · 新匹配</div>
              <div style={{ fontSize: 12, color: sub(isDark), marginTop: 2 }}>你和晴晴的契合度达到76%！</div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
