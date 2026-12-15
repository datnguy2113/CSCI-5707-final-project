import type { Game } from "../components/UI/cards/GameCard";

type GameRecordsResposne = {
    game_records: Game[]
}

const fetchGamesByTournamentId = async (url: string) : Promise<Game[]> => {
    const resposne = await fetch(url);
    const body = await resposne.json() as GameRecordsResposne;
    return body.game_records;
};

export default fetchGamesByTournamentId;