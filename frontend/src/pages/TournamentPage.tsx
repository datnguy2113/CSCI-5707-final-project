import { useContext, useEffect, useState } from "react";
import { useParams } from "react-router";
import fetchTournamentById from "../utils/fetchTournamentById";
import UrlContext, { type UrlList } from "../contexts/UrlContexts";

const TournamentPage = () => {
    const {tourid} = useParams();
    const urlList = useContext(UrlContext) as UrlList;
    const [tournamentName, setTournamentName] = useState<string>("");
    
    useEffect(() => {
        fetchTournamentById(urlList.tournamentURL + `/${tourid}`)
        .then(tournament => setTournamentName(tournament.name))
    }, [])
    

    return (
        <div>
            <div>
                <p>{tournamentName}</p>
            </div>
        </div>
    );
};

export default TournamentPage;