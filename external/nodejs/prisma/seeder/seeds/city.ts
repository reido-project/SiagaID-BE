import { PrismaClient } from "../_prisma/client";
import { citiesData } from "./data/cities";

export async function cities(prisma: PrismaClient){
    console.log("↻ Seeding cities...");

    for(const city of citiesData){
        await prisma.city.upsert({
            where: { id: city.id },
            update: { name: city.name, slug: city.slug },
            create: { id: city.id, name: city.name, slug: city.slug }
        });
    }

    console.log(`✔ Table 'cities' seeded successfully (${citiesData.length} rows).\n`);
}
