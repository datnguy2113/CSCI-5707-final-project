
type ChartType = {
    bars: {
        xLabel: string,
        data1: number,
        color1?: string,
        data2: number,
        color2?: string
    }[],
    barScale: number
};


const DoulbeBarChart = ({bars, barScale} : ChartType) => {
    const startX = 0;
    const startY = 200;
    const dataWidth = 50;
    const SCALE = barScale;
    const GAP = 50;
    const SMALL_GAP = 5;
    
    return (
        <svg viewBox="0 0 250 250" preserveAspectRatio="xMinYMin meet" className="w-full h-[20rem]">
            {bars.map((bar, i) => {
                const w = dataWidth;
                const h1 = bar.data1 *SCALE + 10;
                const h2 = bar.data2 *SCALE + 10;
                const x1 = startX + (w * 2 + GAP + SMALL_GAP) *i;
                const x2 = x1 + w + SMALL_GAP;
                const y1 = startY - h1;
                const y2 = startY - h2;
                return  (
                        <g>
                            <rect
                                width={w}
                                height={h1}
                                x={x1}
                                y={y1}
                                fill={bar.color1}
                                rx={8}
                            />
                            <text
                                x={x1 + w/2}
                                textAnchor="middle"
                                y={y1 - 10}
                                fontWeight={"bold"}
                            >{bar.data1.toFixed(1)}</text>
                            <rect
                                width={w}
                                height={h2}
                                x={x2}
                                y={y2}
                                fill={bar.color2}
                                rx={8}
                            />
                            <text
                                x={x2 + w/2}
                                textAnchor="middle"
                                y={y2 - 10}
                                fontWeight={"bold"}
                            >{bar.data2.toFixed(1)}</text>
                            <text
                                x={x1 + w + SMALL_GAP/2}
                                y={y1 + h1 + 20}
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

export default DoulbeBarChart;