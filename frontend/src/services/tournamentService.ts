import { api } from "../api/api";
import type { Tournament } from "../components/UI/cards/TournamentCards";
import type { TournamentStat } from "../components/UI/cards/TournamentStatCard";


const tournamentService = {
    getAll: async () => {
        return (await api.get<{tournaments: Tournament[]}>("/tournament/all")).tournaments
    },
    getById: async (id: number) => {
        return (await api.get<Tournament>(`/tournament/${id}`))
    },
    getTournamentStatsByTeamId: async (id: number) => {
        return (await api.get<TournamentStat[]>(`/tournament/team/${id}`))
    }
};

export default tournamentService;