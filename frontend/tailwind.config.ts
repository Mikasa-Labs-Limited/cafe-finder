import type { Config } from "tailwindcss";

const config: Config = {
  content: ["./app/**/*.{ts,tsx}", "./components/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        // sampled from the Mikasa Labs logo
        brand: { 50: "#eaf1ff", 400: "#4d94ff", 500: "#0364fb", 600: "#0050e8", 700: "#0034c9", 900: "#001386" },
        ink: { 950: "#010929", 900: "#06123a", 800: "#0d1c4d", 700: "#1a2a60" },
        silver: "#c0c8d7",
      },
    },
  },
  plugins: [],
};
export default config;
