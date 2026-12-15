import type { ReactNode } from "react";
import UrlContext, { type UrlList } from "../../contexts/UrlContexts";

type UrlProviderType = {
    children: ReactNode
}

const UrlProvider = ({children} : UrlProviderType) => {
    const api_url = import.meta.env.VITE_API_URL;
    const urls: UrlList = {
        tournamentURL: api_url + "/tournament",
        allTournamentsURL: api_url + "/tournament/all",
        teamURL: api_url + "/team",
        gameURL: api_url + "/game",
        statURL: api_url + "/stat"
    }

    return (
        <UrlContext
            value={urls}
        >
            {children}
        </UrlContext>
    );

};

export default UrlProvider;