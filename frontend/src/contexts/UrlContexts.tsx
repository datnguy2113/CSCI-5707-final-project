import { createContext } from "react";

export type UrlList = {
    tournamentURL: string,
    teamURL: string,
    gameURL: string,
    statURL: string,
    allTournamentsURL: string,
}
const UrlContext = createContext<UrlList | null>(null)

export default UrlContext;