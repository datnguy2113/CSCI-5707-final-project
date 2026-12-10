import { createContext } from "react";

export type UrlList = {
    tournamentURL: string,
    allTournamentsURL: string,
}
const UrlContext = createContext<UrlList | null>(null)

export default UrlContext;