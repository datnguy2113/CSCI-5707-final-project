import useRankListInTournament from "../../../hooks/useRankListInTournament";
import RankCard from "../cards/RankCard";

const RankList = ({tourid} : {tourid: number}) => {
    const ranks = useRankListInTournament(tourid)

    return (
        <table className="font-bold text-[1.3rem]">
            <thead>
                <tr className="border-2 text-center bg-[#EDDCC6]">
                    <td className="p-[1em]">Rank</td>
                    <td>Team</td>
                    <td>Gender</td>
                    <td>W</td>
                    <td>L</td>
                    <td>Win %</td>
                </tr>
            </thead>
            <tbody>
                {ranks.map((rank, index) => (
                    <RankCard
                        rank={rank}
                        order={index + 1}
                    />
                ))}
            </tbody>
        </table>
    )
};

export default RankList;