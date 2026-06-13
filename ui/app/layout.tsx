import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Cloud ERP",
  description: "Modular Go + Next.js ERP",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className="antialiased font-sans">
        {children}
      </body>
    </html>
  );
}