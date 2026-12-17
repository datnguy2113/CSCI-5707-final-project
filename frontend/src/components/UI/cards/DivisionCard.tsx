export type Division = {
    divid: number,
    min_age: number,
    max_age: number
}

const DivisionCard = ({division, order}: {division: Division, order: number}) => {
    return (
        <tr className="border-2">
            <td className="p-[1em]">{order}</td>
            <td className="p-[1em]">{`${division.min_age} - ${division.max_age}`}</td>
        </tr>
    )

};

export default DivisionCard;