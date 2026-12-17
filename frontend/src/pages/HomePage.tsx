import TournamentList from "../components/UI/lists/TournamentList";
import Chart from "../features/Charts";
import useMonthlyParticipants from "../hooks/useMontlyParticipants";
import useTournamentList from "../hooks/useTournamentList";


export type MonthlyParticipants = {
    month: number,
    teams_num: number
}

export const MONTHS = [
    "January",
    "Febuary",
    "March",
    "April",
    "May",
    "June",
    "July",
    "August",
    "September",
    "October",
    "November",
    "December"
];

const HomePage = () => {
    const participants = useMonthlyParticipants();
    const teams_num = (new Array(12)).fill(0)
    for (let parts of participants) {
        teams_num[parts.month - 1] = parts.teams_num;
    }
    return (
        <div className="flex flex-col gap-4">
            <p className="font-semibold">Number of Teams per month</p>
            <Chart
                bars={teams_num.map((num, i) => {
                    return {
                        xLabel: MONTHS[i],
                        data: num
                    }
                })}
                barScale={2}
            />  
            <TournamentList/>
        </div>
    );
    
    
};

export default HomePage;