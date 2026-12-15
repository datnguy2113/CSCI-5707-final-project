import type { Team } from "../components/UI/cards/TeamCard";


const fetchTeamById = async (url: string) : Promise<Team> => {
    const response = await fetch(url);
    const body = await response.json() as Team;
    return body;
};

export default fetchTeamById;