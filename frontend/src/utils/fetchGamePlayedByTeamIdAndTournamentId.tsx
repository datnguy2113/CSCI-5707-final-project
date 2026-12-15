import type { Game } from "../components/UI/cards/GameCard";

const fetchGamesPlayedByTeamIdAndTournamentId = async (url: string) : Promise<Game[]>  => {
    const resposne = await fetch(url)
    const body = await resposne.json() as {
        game_records: Game[]
    };
    return body.game_records;
}

export default fetchGamesPlayedByTeamIdAndTournamentId;