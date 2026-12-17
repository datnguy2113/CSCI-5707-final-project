export type AvgScore = {
    tid: number,
    avg_score: number,
    name: string,
    is_boy: boolean
}

type AvgScoresResponse = {
    avg_scores: AvgScore[]
}

const fetchAvgScoresByTournamentId = async (url: string) : Promise<AvgScore[]> => {
    const response = await fetch(url);
    const body = await response.json() as AvgScoresResponse;
    console.log(body);
    return body.avg_scores;
};

export default fetchAvgScoresByTournamentId;