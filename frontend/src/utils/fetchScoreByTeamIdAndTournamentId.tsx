export type Score = {
    tid: number,
    score: number,
    name: string
}

type ScoresResposne = {
    scores: Score[]
}

const fetchScoresByTeamIdAndTournamentId = async (url: string) : Promise<Score[]> => {
    const resposne = await fetch(url);
    const body = await resposne.json() as ScoresResposne;
    return body.scores;
};

export default fetchScoresByTeamIdAndTournamentId;