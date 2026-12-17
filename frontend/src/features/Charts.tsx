
type ChartType = {
    bars: {
        xLabel: string,
        data: number,
        color?: string 
    }[]
};

const Chart = ({bars} : ChartType) => {
    const startX = 0;
    const startY = 200;
    const dataWidth = 50;
    const SCALE = 7;
    const GAP = 10;
    
    return (
        <svg viewBox="360 -30 400 400" className="w-full h-[30rem]">
            {bars.map((bar, i) => {
                const w = dataWidth;
                const h = bar.data *SCALE + 10;
                const x = startX + (w + GAP) *i;
                const y = startY - h;
                return  (
                        <g>
                            <rect
                                width={w}
                                height={h}
                                x={x}
                                y={y}
                                fill={bar.color}
                                rx={8}
                            />
                            <text
                                x={x + w/2}
                                textAnchor="middle"
                                y={y - 10}
                                fontWeight={"bold"}
                            >{bar.data.toFixed(1)}</text>
                            <text
                                x={x + w/2}
                                y={y + h + 100}
                                fontSize={12}
                                fontWeight={"bold"}
                                textAnchor="middle"
                                dominantBaseline="middle"
                                transformOrigin={`${x + w/2} ${y + h + 100}`}
                                transform={`rotate(-80)`}

                            >{bar.xLabel}</text>
                        </g>
                        )
            })}
        </svg>
    );


};

export default Chart;