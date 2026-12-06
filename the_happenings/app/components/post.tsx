import React from "react";
export default function PostLayout({ children }: { children: React.ReactNode }) {
    return(
        <div>
            {/*max-w-5xl makes the page wider to fit the sidebar */}
      <main className="max-w-5xl mx-auto p-4 bg-gray-50 min-h-screen w-full text-black">

        {/* Flex container to put feed and sidebar side-by-side */}
        <div className="flex gap-6">

          {/* LEFT COLUMN: Main Feed */}
          <div className="flex-1">
            

            <div className="flex flex-col gap-4">{children}</div>
          </div>
        </div>
      </main>
        </div>
    )
}