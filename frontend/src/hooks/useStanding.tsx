import { useEffect, useState } from "react";
import type { Standing } from "../components/UI/Standing";
import { statService } from "../services/statServices";

const useStanding = (tid: number, tourid: number) => {
    const [standing, setStanding] = useState<Standing | null>(null);
    useEffect(() => {
        statService.getStandingByTidAndTourid(tid, tourid)
        .then(standing => setStanding(standing));
    });
    return standing;
};

export default useStanding;