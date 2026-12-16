import useStanding from "../../hooks/useStanding";

export type Standing =  {
    wins: number,
    losses: number
}

type StandingInforType = {
    tid: number,
    tourid: number
}

const StandingInfor = ({tid, tourid}: StandingInforType) => {
    const standing = useStanding(tid, tourid);
    
    return (
        <div className="font-bold flex gap-1 text-2xl">
            <p>{standing && `(${standing.wins}`}</p>
            <p>-</p>
            <p>{standing && `${standing.losses})`}</p>
        </div>
    );
};

export default StandingInfor;