import { PrismaClient } from "../_prisma/client";
import { contactsData } from "./data/contacts";

export async function contacts(prisma: PrismaClient){
    console.log("↻ Seeding contacts...");

    for(const contact of contactsData){
        const data = {
            type: contact.type,
            price: contact.price,
            contact: contact.contact,
            lastVerified: contact.lastVerified ? new Date(contact.lastVerified) : null
        };

        await prisma.contact.upsert({
            where: { id: contact.id },
            update: data,
            create: { id: contact.id, ...data }
        });
    }

    console.log(`✔ Table 'contacts' seeded successfully (${contactsData.length} rows).\n`);
}
