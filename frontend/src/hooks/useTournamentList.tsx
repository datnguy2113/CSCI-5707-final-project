import { useEffect, useState } from "react";
import type { Tournament } from "../components/UI/cards/TournamentCards";
import tournamentService from "../services/tournamentService";

const useTournamentList = () => {
    const [tournaments, setTournaments] = useState<Tournament[]>([]);

    useEffect(() => {
        tournamentService
        .getAll()
        .then(tours => setTournaments(tours))
    });
    
    return tournaments;
};

export default useTournamentList;