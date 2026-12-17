import useRankListInTournament from "../../../hooks/useRankListInTournament";
import RankCard from "../cards/RankCard";

const RankList = ({tourid} : {tourid: number}) => {
    const ranks = useRankListInTournament(tourid)

    return (
        <div>
            {ranks.map((rank, index) => (
                <RankCard
                    rank={rank}
                    order={index + 1}
                />
            ))}
        </div>
    )
};

export default RankList;