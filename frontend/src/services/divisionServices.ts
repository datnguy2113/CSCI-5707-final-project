import { api } from "../api/api"
import type { Division } from "../components/UI/cards/DivisionCard"

const divisionServices = {
    getDivisionsByTournamentId: async (tourid: number) => {
        return (await api.get<Division[]>(`/division?tourid=${tourid}`))
    }
};

export default divisionServices;