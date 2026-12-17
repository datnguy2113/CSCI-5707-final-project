import { useEffect, useState } from "react";
import type { Division } from "../components/UI/cards/DivisionCard";
import divisionServices from "../services/divisionServices";

const useDivisionList = (tourid: number) => {
    const [divs, setDivs] = useState<Division[]>([]);
    useEffect(() => {
        divisionServices.getDivisionsByTournamentId(tourid)
        .then(divs => setDivs(divs))
    }, [])

    return divs;
};

export default useDivisionList;