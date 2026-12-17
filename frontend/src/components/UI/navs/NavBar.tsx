import { useNavigate } from "react-router";

const NavBar = () => {
    const navigate = useNavigate();
    return (
        <div className="font-bold text-2xl py-[1em]">
            <p className="cursor-pointer" onClick={() => navigate("/")}>FootBall System Management</p>
        </div>
    );
};

export default NavBar;