import { createContext } from "react";

type UrlList = {
    tournamentURL: string
}

const UrlContext = createContext<UrlList | null>(null)

export default UrlContext;