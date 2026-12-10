import type { Tournament } from "../components/UI/cards/TournamentCards";

const fetchTournamentById = async (url: string) : Promise<Tournament> => {
    const response = await fetch(url);
    const body = await response.json() as Tournament
    return body
};

export default fetchTournamentById;