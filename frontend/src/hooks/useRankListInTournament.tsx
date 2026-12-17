import { useEffect, useState } from "react";
import type { Rank } from "../components/UI/cards/RankCard";
import { statService } from "../services/statServices";
import type { Sort } from "../pages/TournamentPage";

const useRankListInTournament = (tourid: number, sort: Sort) => {
    const [ranks, setRanks] = useState<Rank[]>([]);

    useEffect(() => {
        if (sort !== "none") {
            statService.getRankByGenderTournamentId(tourid, sort === "boy")
            .then(ranks => setRanks(ranks));
        }
        else {
            statService.getRankByTournamentId(tourid)
            .then(ranks => setRanks(ranks));
        }
    }, [sort]);

    return ranks;
};

export default useRankListInTournament;