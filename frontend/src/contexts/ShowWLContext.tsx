import { createContext } from "react";

const ShowWLContexts = createContext<{teamId: number} | null>(null);

export default ShowWLContexts;