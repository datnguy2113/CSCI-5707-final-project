import { useEffect, useState } from "react";
import { statService } from "../services/statServices";

export type AvgScoreByDivision = {
    divid: number,
    min_age: number,
    max_age: number,
    avg_score: number
};

const useAvgScoreByDivision = (tourid: number) => {
    const [avgScores, setAvgScores] = useState<AvgScoreByDivision[]>([]);
    
    useEffect(() => {
        statService.getAvgScoreByDivisionInTournament(tourid)
        .then(avgScores => setAvgScores(avgScores));
    }, []);

    return avgScores;
};

export default useAvgScoreByDivision;