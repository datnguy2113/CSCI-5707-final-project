import { useEffect, useState } from "react";
import type { MonthlyParticipants } from "../pages/HomePage";
import { statService } from "../services/statServices";

const useMonthlyParticipants = () => {
    const [partcipants, setParticipants] = useState<MonthlyParticipants[]>([]);

    useEffect(() => {
        statService.getMonthlyParticipants()
        .then(partcipants => setParticipants(partcipants))
    }, []);

    return partcipants;
};

export default useMonthlyParticipants;