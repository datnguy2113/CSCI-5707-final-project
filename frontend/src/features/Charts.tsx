
type ChartType = {
    bars: {
        xLabel: string,
        data: number,
        color?: string
    }[],
    barScale: number,
};

const Chart = ({bars, barScale} : ChartType) => {
    const startX = 0;
    const startY = 200;
    const dataWidth = 50;
    const SCALE = barScale;
    const GAP = 20;
    
    return (
        <svg viewBox="0 0 250 250" preserveAspectRatio="xMinYMin meet" className="w-full h-[20rem]">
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
                                y={y + h + 20}
                                fontSize={12}
                                fontWeight={"bold"}
                                textAnchor="middle"
                                dominantBaseline="middle"

                            >{bar.xLabel}</text>
                        </g>
                        )
            })}
        </svg>
    );


};

export default Chart;