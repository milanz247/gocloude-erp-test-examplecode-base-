"use client";

import React, { useEffect, useState } from "react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";

// Backend එකෙන් එන දත්ත වල ව්‍යුහය (Type Definition)
interface GreetingResponse {
  message: string;
  timestamp: string;
}

export default function HelloPage() {
  const [data, setData] = useState<GreetingResponse | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);

  // Go Backend API එකෙන් දත්ත ලබාගන්නා (Fetch) ක්‍රියාවලිය
  const fetchGreeting = () => {
    setLoading(true);
    setError(null);

    fetch("/api/v1/greeting")
      .then((res) => {
        if (!res.ok) {
          throw new Error("Failed to connect to Golang server.");
        }
        return res.json();
      })
      .then((data: GreetingResponse) => {
        setData(data);
        setLoading(false);
      })
      .catch((err) => {
        setError(err.message);
        setLoading(false);
      });
  };

  // පිටුව load වන පළමු අවස්ථාවේදීම fetchGreeting() ක්‍රියාත්මක කිරීම
  useEffect(() => {
    fetchGreeting();
  }, []);

  return (
    <div className="min-h-screen flex items-center justify-center bg-slate-100 p-6 text-slate-950">
      <Card className="w-full max-w-md shadow-lg border border-slate-200 bg-white">
        
        <CardHeader className="text-center border-b border-slate-100 pb-4">
          <CardTitle className="text-2xl font-bold text-slate-800">
            Golang + Next.js Bridge 🚀
          </CardTitle>
        </CardHeader>

        <CardContent className="pt-6 space-y-4">
          
          {/* 1. Loading සලකුණ */}
          {loading && (
            <p className="text-center text-slate-500 animate-pulse">
              Requesting data from Go Backend...
            </p>
          )}

          {/* 2. Error පණිවිඩය */}
          {error && (
            <div className="bg-red-50 text-red-700 p-4 rounded-md text-sm text-center border border-red-200">
              Error: {error}
            </div>
          )}

          {/* 3. සාර්ථකව ලැබුණු දත්ත ප්‍රදර්ශනය කිරීම */}
          {data && !loading && (
            <div className="text-center space-y-3">
              <div className="p-4 bg-green-50 rounded-lg border border-green-200">
                <h2 className="text-xl font-bold text-green-800">
                  {data.message}
                </h2>
              </div>
              <p className="text-xs text-slate-400">
                Response Timestamp: {data.timestamp}
              </p>
            </div>
          )}

          {/* 4. Refresh Button එක */}
          <div className="flex justify-center pt-2">
            <Button 
              onClick={fetchGreeting} 
              className="bg-blue-600 hover:bg-blue-700 text-white cursor-pointer"
            >
              Get Fresh Greeting
            </Button>
          </div>

        </CardContent>
      </Card>
    </div>
  );
}