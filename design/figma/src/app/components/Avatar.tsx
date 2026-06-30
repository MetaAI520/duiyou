interface AvatarProps {
  src?: string;
  name: string;
  size?: number;
  isAI?: boolean;
  status?: "online" | "away" | "busy" | "offline" | "none";
  isDark?: boolean;
}

const GRADIENTS = [
  "linear-gradient(135deg, #FF7A3D 0%, #FF4D8D 100%)",
  "linear-gradient(135deg, #1FAA59 0%, #0D9488 100%)",
  "linear-gradient(135deg, #1C7ED6 0%, #6366F1 100%)",
  "linear-gradient(135deg, #F59E0B 0%, #EF4444 100%)",
  "linear-gradient(135deg, #8B5CF6 0%, #EC4899 100%)",
];

function getGradient(name: string) {
  const idx = name.charCodeAt(0) % GRADIENTS.length;
  return GRADIENTS[idx];
}

const statusColors: Record<string, string> = {
  online: "#2BD171",
  away: "#FBB040",
  busy: "#FF5A5A",
  offline: "#5C5C68",
  none: "transparent",
};

export function Avatar({ src, name, size = 44, isAI = false, status = "none", isDark = true }: AvatarProps) {
  const fontSize = size * 0.38;
  const initial = name?.[0]?.toUpperCase() || "?";

  return (
    <div style={{ position: "relative", flexShrink: 0 }}>
      <div
        style={{
          width: size,
          height: size,
          borderRadius: 9999,
          overflow: "hidden",
          background: src ? undefined : getGradient(name),
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          border: isAI ? "2px solid transparent" : "none",
          backgroundClip: isAI ? "padding-box" : undefined,
          boxShadow: isAI ? "0 0 0 2px #FF7A3D, 0 0 0 3px rgba(255,77,141,0.4)" : undefined,
          flexShrink: 0,
        }}
      >
        {src ? (
          <img src={src} alt={name} style={{ width: "100%", height: "100%", objectFit: "cover" }} />
        ) : (
          <span style={{ fontSize, fontWeight: 700, color: "#FFFFFF" }}>{initial}</span>
        )}
      </div>
      {status !== "none" && (
        <div
          style={{
            position: "absolute",
            bottom: 1,
            right: 1,
            width: Math.max(size * 0.25, 8),
            height: Math.max(size * 0.25, 8),
            borderRadius: 9999,
            background: statusColors[status],
            border: `2px solid ${isDark ? "#0A0A0C" : "#FFFFFF"}`,
          }}
        />
      )}
    </div>
  );
}
