import type { Tournament } from "../components/UI/cards/TournamentCards";

type TournamentsReponse = {
    tournaments: Tournament[]
} 

const fetchTournaments = async (url: string) : Promise<Tournament[]>=> {
    const response = await fetch(url);
    const body = await response.json() as TournamentsReponse
    return body.tournaments
};

export default fetchTournaments;