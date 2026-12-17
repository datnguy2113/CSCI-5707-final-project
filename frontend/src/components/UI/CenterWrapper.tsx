import type { ReactNode } from "react";

const CenterWrapper = ({children} : {children: ReactNode}) => {
    return (
        <div className="max-w-[70rem] mx-auto">
            {children}
        </div>
    );
};

export default CenterWrapper;