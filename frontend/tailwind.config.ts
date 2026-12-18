import type { Config } from "tailwindcss";

const config: Config = {
  content: ["./app/**/*.{ts,tsx}", "./components/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: { brand: { 50: "#eff4ff", 400: "#60a5fa", 600: "#1d4ed8", 900: "#0b1f4d" }, silver: "#9fb4d6" },
    },
  },
  plugins: [],
};
export default config;
