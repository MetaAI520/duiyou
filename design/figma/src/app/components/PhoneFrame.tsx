import { ReactNode } from "react";

interface PhoneFrameProps {
  children: ReactNode;
  isDark: boolean;
}

export function PhoneFrame({ children, isDark }: PhoneFrameProps) {
  return (
    <div className="relative flex items-center justify-center">
      {/* Phone outer shell */}
      <div
        className="relative overflow-hidden"
        style={{
          width: 375,
          height: 812,
          borderRadius: 44,
          background: isDark ? "#0A0A0C" : "#F8F9FA",
          boxShadow: isDark
            ? "0 0 0 10px #1E1E25, 0 0 0 12px #2A2A33, 0 30px 80px rgba(0,0,0,0.8)"
            : "0 0 0 10px #E9ECEF, 0 0 0 12px #DEE2E6, 0 30px 80px rgba(0,0,0,0.25)",
        }}
      >
        {/* Dynamic Island */}
        <div
          className="absolute top-0 left-1/2 -translate-x-1/2 z-50"
          style={{
            top: 12,
            width: 126,
            height: 34,
            borderRadius: 20,
            background: "#000000",
          }}
        />

        {/* Screen content */}
        <div
          className="absolute inset-0 overflow-hidden"
          style={{
            borderRadius: 44,
            background: isDark ? "#0A0A0C" : "#F8F9FA",
          }}
        >
          {children}
        </div>
      </div>
    </div>
  );
}
