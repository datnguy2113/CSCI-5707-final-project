import { useContext, useEffect, useState } from "react";
import type { Tournament } from "../components/UI/cards/TournamentCards";
import TournamentList from "../components/UI/lists/TournamentList";
import UrlContext, { type UrlList } from "../contexts/UrlContexts";
import fetchTournaments from "../utils/fetchTournaments";

const HomePage = () => {
    const [tournaments, setTournaments] = useState<Tournament[]>([])
    const urlList = useContext(UrlContext) as UrlList

    useEffect(() => {
        fetchTournaments(urlList.allTournamentsURL)
        .then(tournaments => setTournaments(tournaments))
    }, [])
    
    return (
        <>
            <TournamentList
                tournaments={tournaments}
            />
        </>
    );
    
    
};

export default HomePage;