import useDivisionList from "../../../hooks/useDivisionList";
import DivisionCard from "../cards/DivisionCard";

const DivisionList = ({tourid} : {tourid: number}) => {
    const divList = useDivisionList(tourid);

    return (
        <table className="font-bold text-center text-[1.2rem]">
            <thead className="border-2 bg-[#EDDCC6]"
            >
                <tr >
                    <td className="p-[1em]">Division</td>
                    <td className="p-[1em]">Age</td>
                </tr>
            </thead>
            <tbody>
                {divList.map((div, i) => (
                    <DivisionCard
                        order={i + 1}
                        division={div}
                    />
                ))}
            </tbody>
        </table>
    );
};

export default DivisionList;