import { api } from "../api/api"
import type { Rank } from "../components/UI/cards/RankCard";
import type { Standing } from "../components/UI/Standing"
import type { AvgScoreByDivision } from "../hooks/useAvgScoresByDivision";
import type { MonthlyParticipants } from "../pages/HomePage";

export const statService = {
    getStandingByTidAndTourid: async (tid: number, tourid: number) => {
        return (await api.get<Standing>(`/stat/standing?tid=${tid}&tourid=${tourid}`));
    },
    getAvgScoreByDivisionInTournament: async (tourid: number) => {
        return (await api.get<{
            avg_scores: AvgScoreByDivision[]
        }>(`/stat/score/avg/division?tourid=${tourid}`)).avg_scores;
    },
    getRankByTournamentId: async (tourid: number) => {
        return (await api.get<Rank[]>(`/stat/rank?tourid=${tourid}`))
    },
    getRankByGenderTournamentId: async (tourid: number, isBoy: boolean) => {
        return (await api.get<Rank[]>(`/stat/rank?tourid=${tourid}&sort=${isBoy ? "boy" : "girl"}`))
    },
    getMonthlyParticipants: async () => {
        return (await api.get<MonthlyParticipants[]>(`/stat/teams_num`))
    }
    
}