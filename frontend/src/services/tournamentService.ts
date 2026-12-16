import { api } from "../api/api";
import type { Tournament } from "../components/UI/cards/TournamentCards";


const tournamentService = {
    getAll: async () => {
        return (await api.get<{tournaments: Tournament[]}>("/tournament/all")).tournaments
    },
    getById: async (id: number) => {
        return (await api.get<Tournament>(`/tournament/${id}`))
    }
};

export default tournamentService;