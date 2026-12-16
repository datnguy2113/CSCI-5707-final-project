import { api } from "../api/api"
import type { Game } from "../components/UI/cards/GameCard"


const gameService = {
    getByTournamentId: async (id: number) => {
        return (await api.get<{games: Game[]}>(`/game?tourid=${id}`)).games;
    }
};

export default gameService;