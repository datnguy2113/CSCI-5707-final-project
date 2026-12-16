import { api } from "../api/api"
import type { Standing } from "../components/UI/Standing"

export const statService = {
    getStandingByTidAndTourid: async (tid: number, tourid: number) => {
        return (await api.get<Standing>(`/stat/standing?tid=${tid}&tourid=${tourid}`));
    }
}