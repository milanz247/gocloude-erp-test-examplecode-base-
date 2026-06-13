import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "export", // Static export සක්‍රීය කිරීම
  images: {
    unoptimized: true, // Image optimization අක්‍රිය කිරීම (Server එකක් නැති නිසා)
  },
  trailingSlash: true, // HTML paths නිවැරදිව හඳුනා ගැනීමට
};

export default nextConfig;