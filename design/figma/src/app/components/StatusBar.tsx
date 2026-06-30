interface StatusBarProps {
  isDark: boolean;
  time?: string;
}

export function StatusBar({ isDark, time = "9:41" }: StatusBarProps) {
  const textColor = isDark ? "#FFFFFF" : "#212529";
  return (
    <div
      className="flex items-end justify-between px-6 relative z-10"
      style={{ height: 44, paddingBottom: 8 }}
    >
      <span style={{ fontSize: 15, fontWeight: 600, color: textColor, letterSpacing: -0.3 }}>
        {time}
      </span>
      <div className="absolute left-1/2 -translate-x-1/2 bottom-0 h-[34px] w-[126px] bg-black rounded-[20px]" style={{ bottom: 4 }} />
      <div className="flex items-center gap-[6px]">
        {/* Signal */}
        <svg width="17" height="12" viewBox="0 0 17 12" fill="none">
          <rect x="0" y="4" width="3" height="8" rx="1" fill={textColor} />
          <rect x="4.5" y="2.5" width="3" height="9.5" rx="1" fill={textColor} />
          <rect x="9" y="1" width="3" height="11" rx="1" fill={textColor} />
          <rect x="13.5" y="0" width="3" height="12" rx="1" fill={textColor} />
        </svg>
        {/* WiFi */}
        <svg width="16" height="12" viewBox="0 0 16 12" fill="none">
          <path d="M8 9.5C8.83 9.5 9.5 10.17 9.5 11C9.5 11.83 8.83 12.5 8 12.5C7.17 12.5 6.5 11.83 6.5 11C6.5 10.17 7.17 9.5 8 9.5Z" fill={textColor} />
          <path d="M8 6C9.9 6 11.6 6.77 12.83 8L14.25 6.58C12.65 4.97 10.43 4 8 4C5.57 4 3.35 4.97 1.75 6.58L3.17 8C4.4 6.77 6.1 6 8 6Z" fill={textColor} />
          <path d="M8 2C11.31 2 14.27 3.37 16.38 5.62L17.8 4.2C15.32 1.58 11.85 0 8 0C4.15 0 0.68 1.58 -1.8 4.2L-0.38 5.62C1.73 3.37 4.69 2 8 2Z" fill={textColor} opacity="0.5" />
        </svg>
        {/* Battery */}
        <div className="flex items-center gap-[1px]">
          <div
            style={{
              width: 25,
              height: 12,
              borderRadius: 3,
              border: `1.5px solid ${textColor}`,
              padding: 1.5,
              display: "flex",
              alignItems: "center",
            }}
          >
            <div style={{ width: "80%", height: "100%", borderRadius: 1.5, background: textColor }} />
          </div>
          <div style={{ width: 2, height: 5, borderRadius: "0 1px 1px 0", background: textColor, opacity: 0.4 }} />
        </div>
      </div>
    </div>
  );
}
