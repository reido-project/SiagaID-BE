import { PrismaClient } from "../_prisma/client";
import { districtsData } from "./data/districts";

export async function districts(prisma: PrismaClient){
    console.log("↻ Seeding districts...");

    for(const district of districtsData){
        await prisma.district.upsert({
            where: { id: district.id },
            update: { name: district.name, slug: district.slug, cityId: district.cityId },
            create: { id: district.id, name: district.name, slug: district.slug, cityId: district.cityId }
        });
    }

    console.log(`✔ Table 'districts' seeded successfully (${districtsData.length} rows).\n`);
}
