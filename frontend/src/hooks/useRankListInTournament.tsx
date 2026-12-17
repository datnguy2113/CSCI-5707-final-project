import { useEffect, useState } from "react";
import type { Rank } from "../components/UI/cards/RankCard";
import { statService } from "../services/statServices";

const useRankListInTournament = (tourid: number) => {
    const [ranks, setRanks] = useState<Rank[]>([]);

    useEffect(() => {
        statService.getRankByTournamentId(tourid)
        .then(ranks => setRanks(ranks));
    }, []);

    return ranks;
};

export default useRankListInTournament;