// Shared by benefit unlocks, customs and save migration. Amounts are in ducats.
export const investmentThresholds=[0,10_000_000,50_000_000,150_000_000,400_000_000,1_000_000_000];
export const investmentLevel=(amount:number)=>investmentThresholds.filter(n=>n<=amount).length-1;
export const investmentTariffDiscount=(amount:number)=>.15*Math.min(1,Math.max(0,amount)/investmentThresholds[5]);
