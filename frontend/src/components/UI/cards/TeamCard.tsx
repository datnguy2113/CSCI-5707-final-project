import { useState } from "react";
import { Link, useParams, useSearchParams } from "react-router";

export type Team = {
    tid: number,
    name: string
}

type TeamCardType = {
    team: Team
}

const TeamCard = ({team} : TeamCardType) => {
    const {tourid} = useParams();

    return (
        <Link
            to={`/team/${team.tid}?tourid=${tourid}`}
        >
            <div className="p-[.5em] border-[.2em] rounded-[.5em]">
                <p className="font-bold text-2xl cursor-pointer">{team.name}</p>
            </div>
        </Link>
    );
};

export default TeamCard;