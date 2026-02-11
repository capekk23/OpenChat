import { Router } from 'express';
import { createServer, getServers, getChannels } from '../controllers/serverController';
import { authMiddleware } from '../middleware/authMiddleware';

const router = Router();

router.use(authMiddleware);

router.post('/', createServer);
router.get('/', getServers);
router.get('/:serverId/channels', getChannels);

export default router;
