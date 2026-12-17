import { useEffect, useState } from "react";
import type { TournamentStat } from "../components/UI/cards/TournamentStatCard";
import tournamentService from "../services/tournamentService";

const useTournamentStartList = (id: number) => {
    const [tournaments, setTournaments] = useState<TournamentStat[]>([]);

    useEffect(() => {
        tournamentService.getTournamentStatsByTeamId(id)
        .then(tournaments => setTournaments(tournaments));
    }, []);
    return tournaments;
};

export default useTournamentStartList