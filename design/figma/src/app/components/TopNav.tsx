import { ReactNode } from "react";
import { ChevronLeft } from "lucide-react";

interface TopNavProps {
  isDark: boolean;
  title?: string;
  subtitle?: string;
  leftAction?: ReactNode;
  rightAction?: ReactNode;
  onBack?: () => void;
  showBack?: boolean;
  transparent?: boolean;
  large?: boolean;
}

export function TopNav({
  isDark,
  title,
  subtitle,
  leftAction,
  rightAction,
  onBack,
  showBack = false,
  transparent = false,
  large = false,
}: TopNavProps) {
  const bg = transparent ? "transparent" : isDark ? "rgba(21,21,26,0.92)" : "rgba(255,255,255,0.92)";
  const borderColor = isDark ? "#2A2A33" : "#E9ECEF";
  const textColor = isDark ? "#FFFFFF" : "#212529";
  const subColor = isDark ? "#7C7C88" : "#868E96";

  return (
    <div
      style={{
        height: large ? 64 : 44,
        background: bg,
        borderBottom: transparent ? "none" : `1px solid ${borderColor}`,
        display: "flex",
        alignItems: "center",
        paddingLeft: 16,
        paddingRight: 16,
        backdropFilter: transparent ? "none" : "blur(20px)",
        flexShrink: 0,
      }}
    >
      {/* Left */}
      <div style={{ width: 72, display: "flex", alignItems: "center" }}>
        {showBack ? (
          <button
            onClick={onBack}
            style={{
              display: "flex",
              alignItems: "center",
              gap: 2,
              background: "none",
              border: "none",
              cursor: "pointer",
              color: "var(--primary)",
              padding: "10px 0",
              minWidth: 44,
            }}
          >
            <ChevronLeft size={20} />
            <span style={{ fontSize: 17, color: "var(--primary)" }}>返回</span>
          </button>
        ) : leftAction}
      </div>

      {/* Center */}
      <div style={{ flex: 1, textAlign: "center" }}>
        {title && (
          <div>
            <div style={{ fontSize: large ? 20 : 17, fontWeight: 600, color: textColor, lineHeight: 1.3 }}>
              {title}
            </div>
            {subtitle && (
              <div style={{ fontSize: 12, color: subColor, marginTop: 1 }}>{subtitle}</div>
            )}
          </div>
        )}
      </div>

      {/* Right */}
      <div style={{ width: 72, display: "flex", alignItems: "center", justifyContent: "flex-end" }}>
        {rightAction}
      </div>
    </div>
  );
}
