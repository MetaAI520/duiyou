import { MessageCircle, Compass, User, Settings } from "lucide-react";

interface TabBarProps {
  isDark: boolean;
  activeTab: string;
  onTabChange: (tab: string) => void;
  unreadCounts?: Record<string, number>;
}

const tabs = [
  { id: "chat", label: "聊天", Icon: MessageCircle },
  { id: "discovery", label: "发现", Icon: Compass },
  { id: "persona", label: "画像", Icon: User },
  { id: "me", label: "我的", Icon: Settings },
];

export function TabBar({ isDark, activeTab, onTabChange, unreadCounts = {} }: TabBarProps) {
  const bg = isDark ? "#15151A" : "#FFFFFF";
  const borderColor = isDark ? "#2A2A33" : "#E9ECEF";
  const activeColor = "var(--primary)";
  const inactiveColor = isDark ? "#7C7C88" : "#868E96";

  return (
    <div
      style={{
        height: 83,
        background: bg,
        borderTop: `1px solid ${borderColor}`,
        display: "flex",
        alignItems: "flex-start",
        paddingTop: 8,
        backdropFilter: "blur(20px)",
      }}
    >
      {tabs.map(({ id, label, Icon }) => {
        const isActive = activeTab === id;
        const count = unreadCounts[id] || 0;
        return (
          <button
            key={id}
            onClick={() => onTabChange(id)}
            style={{
              flex: 1,
              display: "flex",
              flexDirection: "column",
              alignItems: "center",
              gap: 3,
              padding: "0 4px",
              background: "none",
              border: "none",
              cursor: "pointer",
              minHeight: 44,
              position: "relative",
            }}
          >
            <div style={{ position: "relative" }}>
              <Icon
                size={24}
                style={{
                  color: isActive ? activeColor : inactiveColor,
                  fill: isActive ? activeColor : "none",
                  strokeWidth: isActive ? 2 : 1.8,
                  transition: "all 150ms",
                }}
              />
              {count > 0 && (
                <div
                  style={{
                    position: "absolute",
                    top: -3,
                    right: -3,
                    width: 8,
                    height: 8,
                    borderRadius: 9999,
                    background: "#E03131",
                  }}
                />
              )}
            </div>
            <span
              style={{
                fontSize: 11,
                color: isActive ? activeColor : inactiveColor,
                fontWeight: isActive ? 600 : 400,
                transition: "all 150ms",
              }}
            >
              {label}
            </span>
          </button>
        );
      })}
    </div>
  );
}
