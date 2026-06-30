import { ReactNode } from "react";

type BubbleType = "ai-companion" | "ai-avatar" | "self" | "other" | "system" | "takeover" | "handshake";

interface ChatBubbleProps {
  type: BubbleType;
  isDark: boolean;
  children: ReactNode;
  time?: string;
  showAIBadge?: boolean;
  showAIHint?: boolean;
}

export function ChatBubble({ type, isDark, children, time, showAIBadge, showAIHint }: ChatBubbleProps) {
  if (type === "system") {
    return (
      <div style={{ display: "flex", justifyContent: "center", margin: "8px 0" }}>
        <div
          style={{
            borderRadius: 9999,
            background: isDark ? "rgba(42,42,51,0.8)" : "rgba(233,236,239,0.9)",
            padding: "4px 12px",
            fontSize: 12,
            color: isDark ? "#7C7C88" : "#868E96",
          }}
        >
          {children}
        </div>
      </div>
    );
  }

  if (type === "takeover") {
    return (
      <div
        style={{
          borderRadius: 16,
          background: "linear-gradient(135deg, #FF7A3D 0%, #FF4D8D 100%)",
          padding: "12px 16px",
          margin: "8px 0",
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
          <span style={{ fontSize: 16 }}>⚡</span>
          <span style={{ fontSize: 14, fontWeight: 600, color: "#FFFFFF" }}>该你上场了</span>
        </div>
        <button
          style={{
            borderRadius: 9999,
            background: "rgba(255,255,255,0.25)",
            border: "1px solid rgba(255,255,255,0.4)",
            padding: "6px 14px",
            fontSize: 13,
            fontWeight: 600,
            color: "#FFFFFF",
            cursor: "pointer",
          }}
        >
          接管对话
        </button>
      </div>
    );
  }

  if (type === "handshake") {
    return (
      <div
        style={{
          borderRadius: 20,
          background: isDark ? "#1E1E25" : "#FFFFFF",
          border: "none",
          overflow: "hidden",
          margin: "8px 0",
          boxShadow: isDark ? "0 2px 8px rgba(0,0,0,0.4)" : "0 2px 8px rgba(0,0,0,0.06)",
        }}
      >
        <div style={{ height: 2, background: "linear-gradient(135deg, #FF7A3D 0%, #FF4D8D 100%)" }} />
        <div style={{ padding: "14px 16px" }}>{children}</div>
      </div>
    );
  }

  const isRight = type === "self";
  const isAI = type === "ai-companion" || type === "ai-avatar";

  let bubbleStyle: React.CSSProperties = {};
  let borderRadius = "";

  if (type === "ai-companion") {
    bubbleStyle = {
      background: "linear-gradient(135deg, #FF7A3D 0%, #FF4D8D 100%)",
      color: "#FFFFFF",
    };
    borderRadius = "4px 18px 18px 18px";
  } else if (type === "ai-avatar") {
    bubbleStyle = {
      background: isDark ? "rgba(255,122,61,0.18)" : "rgba(255,122,61,0.12)",
      border: "1px solid rgba(255,122,61,0.3)",
      color: isDark ? "#FFFFFF" : "#212529",
      backdropFilter: "blur(8px)",
    };
    borderRadius = "4px 18px 18px 18px";
  } else if (type === "self") {
    bubbleStyle = {
      background: "#FF7A3D",
      color: "#FFFFFF",
    };
    borderRadius = "18px 4px 18px 18px";
  } else {
    bubbleStyle = {
      background: isDark ? "#2A2A33" : "#F1F3F5",
      color: isDark ? "#FFFFFF" : "#212529",
    };
    borderRadius = "12px";
  }

  return (
    <div
      style={{
        display: "flex",
        flexDirection: "column",
        alignItems: isRight ? "flex-end" : "flex-start",
        margin: "4px 0",
      }}
    >
      <div style={{ maxWidth: "75%", position: "relative" }}>
        {showAIBadge && (
          <div
            style={{
              position: "absolute",
              top: -8,
              right: -8,
              borderRadius: 8,
              background: "linear-gradient(135deg, #FF7A3D 0%, #FF4D8D 100%)",
              padding: "2px 6px",
              fontSize: 10,
              fontWeight: 600,
              color: "#FFFFFF",
              zIndex: 1,
              whiteSpace: "nowrap",
            }}
          >
            🤖 AI
          </div>
        )}
        <div
          style={{
            borderRadius,
            padding: "10px 14px",
            fontSize: 14,
            lineHeight: 1.5,
            ...bubbleStyle,
          }}
        >
          {children}
        </div>
      </div>
      {showAIHint && (
        <div style={{ fontSize: 11, color: isDark ? "#5C5C68" : "#ADB5BD", marginTop: 3, paddingLeft: 4 }}>
          💡 由AI替身模仿你的风格发出
        </div>
      )}
      {time && (
        <div style={{ fontSize: 11, color: isDark ? "#5C5C68" : "#ADB5BD", marginTop: 3, paddingLeft: 4, paddingRight: 4 }}>
          {time}
        </div>
      )}
    </div>
  );
}
