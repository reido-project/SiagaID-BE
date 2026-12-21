import { PrismaClient } from "../_prisma/client";
import { contactsData } from "./data/contacts";
import { facilitiesData } from "./data/facilities";

export async function facilities(prisma: PrismaClient){
    console.log("↻ Seeding facilities...");

    const validContactIds = new Set(contactsData.map((c) => c.id));
    const skipped: { facility: string; contactIds: number[] }[] = [];

    for(const facility of facilitiesData){
        // Hanya hubungkan kontak yang memang ada di data contacts
        const contactIds = facility.contactIds.filter((id) => validContactIds.has(id));
        const missing = facility.contactIds.filter((id) => !validContactIds.has(id));
        if(missing.length) skipped.push({ facility: `#${facility.id} ${facility.name}`, contactIds: missing });

        const data = {
            category: facility.category,
            name: facility.name,
            districtId: facility.districtId,
            address: facility.address,
            latitude: facility.latitude,
            longitude: facility.longitude
        };

        await prisma.facility.upsert({
            where: { id: facility.id },
            update: { ...data, contacts: { set: contactIds.map((id) => ({ id })) } },
            create: { id: facility.id, ...data, contacts: { connect: contactIds.map((id) => ({ id })) } }
        });
    }

    if(skipped.length){
        console.warn(`⚠ ${skipped.length} facilities refer to contact IDs that don't exist in contacts data (link skipped):`);
        for(const s of skipped) console.warn(`  - ${s.facility}: contact ${s.contactIds.join(", ")}`);
    }

    console.log(`✔ Table 'facilities' seeded successfully (${facilitiesData.length} rows).\n`);
}
