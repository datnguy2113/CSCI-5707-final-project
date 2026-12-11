import type { Team } from "../components/UI/cards/TeamCard";

const fetchTeamByTournamentId = async (url: string) : Promise<Team[]> => {
    const response = await fetch(url)
    const body = await response.json() as {teams: Team[]}
    return body.teams;
};

export default fetchTeamByTournamentId;